package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"path/filepath"

	"andreas-marschke.name/paperless/paperless-paperboy/config"
	"andreas-marschke.name/paperless/paperless-paperboy/service"
)


func init() {
	rootCmd.AddCommand(botCmd)
}

var botCmd = &cobra.Command{
	Use:   "bot",
	Short: "Run the Telegram Bot Service",
	Run: func(cmd *cobra.Command, args []string) {
		RunService()
	},
}

// Start the Service listening for Telegram Events
func RunService() {
	var err error
	var confPathAbs string

	confPathAbs, err = filepath.Abs(configPath)
	if err != nil {
		panic(fmt.Sprintf("%v, %v", err, confPathAbs))
	}

	conf, err = config.FromJSON(confPathAbs)

	if err != nil {
		panic(err)
	}

	var telegram = service.NewTelegramService(conf)

	telegram.StartBot()
}
