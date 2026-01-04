package cmd

import (
	"fmt"
	"strings"

	"github.com/rs/zerolog/log"
	"github.com/sahilm/fuzzy"
	"github.com/spf13/cobra"

	"github/zqr233qr/cmd-wiz/internal/context"
	"github/zqr233qr/cmd-wiz/internal/history"
	"github/zqr233qr/cmd-wiz/internal/llm"
	"github/zqr233qr/cmd-wiz/internal/tui"
)

var (
	buffer string
	cursor int
	mode   string
)

var suggestCmd = &cobra.Command{
	Use:   "suggest",
	Short: "Provide command suggestions based on context",
	Run: func(cmd *cobra.Command, args []string) {
		log.Debug().
			Str("buffer", buffer).
			Int("cursor", cursor).
			Str("mode", mode).
			Msg("Suggest command started")
		
		var matches []string
		var err error

		// 获取历史记录
		commands, _ := history.GetHistoryCommands()
		
		// Log sample history for debugging
		sampleSize := 10
		if len(commands) < sampleSize {
			sampleSize = len(commands)
		}
		log.Debug().
			Int("total_history", len(commands)).
			Strs("history_sample_top_newest", commands[:sampleSize]).
			Msg("Loaded history commands")

		if mode == "smart" {
			// --- 智能模式 ---
			log.Debug().Msg("Entering Smart Mode workflow")
			client := llm.NewClient()
			ctx, err := context.GetContext()
			if err != nil {
				log.Error().Err(err).Msg("Failed to get context, falling back to fast mode")
				matches = getFastMatches(buffer, commands)
			} else {
				// 构建 Prompt
				recentHistory := ""
				if len(commands) > 10 {
					recentHistory = strings.Join(commands[:10], "\n")
				} else {
					recentHistory = strings.Join(commands, "\n")
				}
				
				files := strings.Join(ctx.Files, ", ")
				
				log.Debug().
					Str("pwd", ctx.Pwd).
					Int("file_count", len(ctx.Files)).
					Strs("files_sample", ctx.Files).
					Msg("Context gathered")

				prompt := fmt.Sprintf("当前目录: %s\n目录文件列表: [%s]\n最近历史命令:\n%s\n\n用户当前输入 Buffer: '%s'\n\n请推荐 3-5 个命令。", 
					ctx.Pwd, files, recentHistory, buffer)

				matches, err = client.SuggestCommands(prompt)
				if err != nil {
					log.Error().Err(err).Msg("Smart mode LLM error, falling back to fast mode")
					matches = getFastMatches(buffer, commands)
				}
			}

		} else {
			// --- 快速模式 (默认) ---
			log.Debug().Msg("Entering Fast Mode workflow")
			matches = getFastMatches(buffer, commands)
		}

		log.Debug().Int("match_count", len(matches)).Strs("matches", matches).Msg("Candidates ready")

		if len(matches) == 0 {
			log.Warn().Msg("No matches found, exiting")
			return
		}

		// 显示 TUI 选择
		choice, err := tui.SelectCommand(matches)
		if err != nil {
			log.Error().Err(err).Msg("TUI error or canceled")
			return
		}

		// 输出结果
		if choice != "" {
			log.Info().Str("selected", choice).Msg("User made a selection")
			fmt.Print(choice)
		} else {
			log.Debug().Msg("User canceled selection")
		}
	},
}

func getFastMatches(buf string, historyCmds []string) []string {
	var matches []string
	if buf == "" {
		if len(historyCmds) > 20 {
			matches = historyCmds[:20]
		} else {
			matches = historyCmds
		}
	} else {
		fuzzyMatches := fuzzy.Find(buf, historyCmds)
		for _, m := range fuzzyMatches {
			matches = append(matches, m.Str)
		}
		if len(matches) > 20 {
			matches = matches[:20]
		}
	}
	return matches
}

func init() {
	rootCmd.AddCommand(suggestCmd)
	
	suggestCmd.Flags().StringVarP(&buffer, "buffer", "b", "", "Current command line buffer")
	suggestCmd.Flags().IntVarP(&cursor, "cursor", "c", 0, "Current cursor position")
	suggestCmd.Flags().StringVarP(&mode, "mode", "m", "fast", "Mode: fast or smart")
}
