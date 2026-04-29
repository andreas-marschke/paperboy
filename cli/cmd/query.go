package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"log"
	"os"
	"path/filepath"

	"andreas-marschke.name/paperless/paperless-paperboy/config"
	"andreas-marschke.name/paperless/paperless-paperboy/service"
)

var outputPath string

func init() {
	queryCmd.PersistentFlags().StringVar(&outputPath, "output", "", "Output file path")

	rootCmd.AddCommand(queryCmd)
}

var queryCmd = &cobra.Command{
	Use:   "query",
	Short: "Send commands from the CLI instead of telegram",
	Long: "Use this command to run commands against the bot just like you woulde from telegram.",
	Run: func(cmd *cobra.Command, args []string) {
		RunQuery(cmd, args)
	},
}


// Run `query` command on CLI.
//
// Example:
//     telegram-bot-service query check maxduty
//
func RunQuery(cmd *cobra.Command, args []string ) {
	var err error
	var confPathAbs string

	if configPath != "" {
		confPathAbs, err = filepath.Abs(configPath)
		if err != nil {
			panic(err)
		}

		conf, err = config.FromJSON(confPathAbs)

		if err != nil {
			panic(err)
		}
	} else {
		log.Println("No Config provided, exiting...")
		os.Exit(0)
	}

	var cmds service.Commands
	cmds, err = service.CommandsFromConfig(conf)
	if err != nil {
		log.Printf("Failed to Load Config: %v", err)
	}
	cmds.RegisterCommands()
	message, err := cmds.Parser.ParseArgs(args)

	if err != nil {
		panic(err)
	}

	if message.Image != nil && outputPath != "" {
		destFile := filepath.Join(outputPath, "image.png")
		destAbsPath, _ := filepath.Abs(destFile)
		os.WriteFile(destAbsPath, message.Image,os.ModeAppend)
	}

	if len(message.Files) != 0 && outputPath != "" {
		for _, f := range message.Files {
			destFile := filepath.Join(outputPath, f.FileName)
			destAbsPath, _ := filepath.Abs(destFile)
			os.WriteFile(destAbsPath, f.Data, os.ModeAppend)
		}
	}

	fmt.Println(message.Message)

	if message.Choices != nil {
		for _, choice := range message.Choices {
			fmt.Printf("[%v] - %v\n", choice.Id, choice.Text)
		}
	}
	os.Exit(0)
}
