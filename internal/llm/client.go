package llm

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
	openai "github.com/sashabaranov/go-openai"
)

type Client struct {
	client *openai.Client
	model  string
}

func NewClient() *Client {
	apiKey := os.Getenv("CMDWIZ_API_KEY")
	baseURL := os.Getenv("CMDWIZ_API_BASE")
	model := os.Getenv("CMDWIZ_MODEL")

	if model == "" {
		model = openai.GPT3Dot5Turbo // Default
	}

	config := openai.DefaultConfig(apiKey)
	if baseURL != "" {
		config.BaseURL = strings.TrimRight(baseURL, "/")
	}

	log.Debug().
		Str("model", model).
		Str("base_url", config.BaseURL).
		Msg("Initializing LLM Client")

	return &Client{
		client: openai.NewClientWithConfig(config),
		model:  model,
	}
}

func (c *Client) SuggestCommands(prompt string) ([]string, error) {
	log.Debug().Str("prompt", prompt).Msg("Sending request to LLM")
	
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	systemPrompt := `你是一个命令行(Shell)智能补全助手。
根据提供的上下文（当前目录、文件列表、历史命令）以及用户当前输入的命令片段，预测用户最想执行的 3 到 5 个命令。

要求：
1. 返回结果必须是严格的 JSON 字符串数组格式，例如：["git status", "ls -la"]
2. 不要包含任何 Markdown 格式（如 json 代码块标记），不要包含任何解释性文字。
3. 如果用户输入为空或不明确，基于历史和目录上下文给出最合理的建议。
4. 确保命令在当前上下文中是合法且安全的。`

	resp, err := c.client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model: c.model,
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleSystem,
					Content: systemPrompt,
				},
				{
					Role:    openai.ChatMessageRoleUser,
					Content: prompt,
				},
			},
			Temperature: 0.3, // Low temperature for deterministic commands
		},
	)

	if err != nil {
		log.Error().Err(err).Msg("LLM Request failed")
		return nil, err
	}

	if len(resp.Choices) == 0 {
		log.Warn().Msg("LLM returned no choices")
		return []string{}, nil
	}

	content := resp.Choices[0].Message.Content
	log.Debug().Str("raw_response", content).Msg("LLM Response Received")

	// Clean up content
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")

	var suggestions []string
	if err := json.Unmarshal([]byte(content), &suggestions); err != nil {
		log.Warn().Err(err).Str("content", content).Msg("JSON unmarshal failed, falling back to line splitting")
		// Fallback: try to split by newline
		lines := strings.Split(content, "\n")
		for _, l := range lines {
			l = strings.TrimSpace(l)
			if l != "" && !strings.HasPrefix(l, "[") && !strings.HasPrefix(l, "]") {
				suggestions = append(suggestions, l)
			}
		}
	}

	return suggestions, nil
}