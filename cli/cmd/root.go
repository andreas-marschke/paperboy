package cmd

import (
	"fmt"
	"os"

	"andreas-marschke.name/paperless/paperless-paperboy/config"
	"github.com/spf13/cobra"
)

var configPath string
var conf config.Config

var rootCmd = &cobra.Command{
	Use:   "paperboy",
	Short: "Connect to your Paperless NGX instance and manage documents from Telegram.",
	Long:  `A Telegram Bot to manage Paperless-NGX Documents via Telegram`,
	Run: func(cmd *cobra.Command, args []string) {
		_ = cmd.Help()
		os.Exit(0)
	},
}

// Root cobra.Command
func Root() {
	rootCmd.PersistentFlags().StringVar(&configPath, "config", "", "Configuration file path")
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
