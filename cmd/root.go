package cmd

import (
	"os"

	"github.com/spf13/cobra"
	"github/zqr233qr/cmd-wiz/internal/logger"
)

var debug bool

var rootCmd = &cobra.Command{
	Use:   "cmdWiz",
	Short: "A smart CLI autocomplete tool",
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		logger.Init(debug)
	},
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		logger.Close()
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&debug, "debug", false, "Enable debug logging to /tmp/cmdwiz.log")
}
