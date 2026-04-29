package service

import (
	"fmt"
	"log"
	"strings"

	"andreas-marschke.name/paperless/paperless-paperboy/config"
	"andreas-marschke.name/paperless/paperless-paperboy/service/bot"
	"andreas-marschke.name/paperless/paperless-paperboy/service/paperless"
)

type Commands struct {
	Paperless paperless.PaperlessClient
	Parser *bot.Parser
}

func CommandsFromConfig(conf config.Config) (cmds Commands, err error) {
	if err != nil {
		return
	}
	return Commands{
		Parser: bot.CreateRootParser(),
		Paperless: paperless.NewClient(conf.Paperless),
	}, nil
}

// Registers Commands for the bot and query endpoint to handle
func (c *Commands) RegisterCommands() {
	c.Parser.AddCommand(c.Parser.CreateCommand(
		"paperless",
		"Fetch documents from Paperless",
		c.Parser.Arguments(
			c.Parser.CreateArgument("list <tag>", "List Documents by Tag"),
			c.Parser.CreateArgument("search <query>", "Search Paperless-NGX for a document by title or content"),
			c.Parser.CreateArgument("download <id>[,<id>...]", "Download Document"),
		),
		func(args []string) (message bot.ResponseData, err error) {
			log.Printf("Args: %v", args)
			if len(args) >= 2 {

				switch args[0] {
				case "search":
					query := strings.Join(args[1:], " ")
					docs := c.Paperless.SearchByText(query)
					choices := make([]bot.Choice, 0)

					for _, doc := range docs.Documents {
						choices = append(choices, bot.Choice{Text: doc.Title, Id: doc.Id, Command: fmt.Sprintf("paperless download %v", doc.Id)})
					}
					return bot.ResponseData{Message: "Download:", Choices: choices}, nil
				case "list":
					list := c.Paperless.ListByTag(args[1])

					choices := make([]bot.Choice, 0)

					for _, doc := range list.Documents {
						choices = append(choices, bot.Choice{Text: doc.Title, Id: doc.Id, Command: fmt.Sprintf("paperless download %v", doc.Id)})
					}
					return bot.ResponseData{Message: "Download:", Choices: choices}, nil
				case "download":
					if strings.Contains(args[1], ",") {
						ids := strings.Split(args[1], ",")
						files := make([]bot.ResponseFile, 0)

						for _, id := range ids {
							data := c.Paperless.DownloadDocument(id)
							files = append(files, bot.ResponseFile{
								Name: data.FileName,
								FileName: data.FileName,
								FileExtension: data.FileExtension,
								Title: data.Title,
								Data: data.File,
							})
						}
						return bot.ResponseData{
							Message: "Files Downloaded!",
							Files: files,
						}, nil
					} else {
						data := c.Paperless.DownloadDocument(args[1])
						return bot.ResponseData{
							Message: "File Downloaded!",
							Files: []bot.ResponseFile{{
								Name: data.FileName,
								FileName: data.FileName,
								FileExtension: data.FileExtension,
								Title: data.Title,
								Data: data.File,
							}},
						}, nil
					}

				default:
					break
				}
			}
			return bot.ResponseData{Message: fmt.Sprintf("Too Few Arguments! Args{%v}", args)}, nil
		}),
	)
}
