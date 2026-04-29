package service

import (
	"log"
	"andreas-marschke.name/paperless/paperless-paperboy/config"
	"andreas-marschke.name/paperless/paperless-paperboy/service/bot"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"strconv"
)

type TelegramService struct {
	Config   config.TelegramBotConfig
	Commands Commands
}

func NewTelegramService(conf config.Config) (service TelegramService) {
	commands, err := CommandsFromConfig(conf)
	if err != nil {
		panic(err)
	}
	commands.RegisterCommands()
	service = TelegramService{Commands: commands, Config: conf.Bot}

	return
}

func (t *TelegramService) StartBot() {

	tgbot, err := tgbotapi.NewBotAPI(t.Config.Token)

	if err != nil {
		log.Printf("Error: Could not find a valid Telegram Token!")
		log.Panic(err)
	}

	tgbot.Debug = false

	log.Printf("Authorized on account %s", tgbot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	var chatID int64
	chatID, err = strconv.ParseInt(t.Config.ChatID, 10, 0)
	if err != nil {
		log.Panic(err)
	}

	bootMsg := tgbotapi.NewMessage(chatID, "Starting Paperless Paperboy Telegram Bot")
	if _, err := tgbot.Send(bootMsg); err != nil {
		log.Panic(err)
	}
	updates := tgbot.GetUpdatesChan(u)

	for update := range updates {
		if update.CallbackQuery != nil {
			log.Printf("ID: %v, Data: %v", update.CallbackQuery.ID, update.CallbackQuery.Data)
			var commandResult, err = t.Commands.Parser.Parse(update.CallbackQuery.Data)
			t.ProcessCommandResult(chatID, commandResult, err, tgbot)
			continue
		}

		if update.Message == nil {
			continue
		}

		if !update.Message.IsCommand() {

			var commandResult, err = t.Commands.Parser.Parse(update.Message.Text)
			t.ProcessCommandResult(chatID, commandResult, err, tgbot)
			continue
		}
	}
}


func (t *TelegramService) ProcessCommandResult(ChatId int64, commandResult bot.ResponseData, err error, bot *tgbotapi.BotAPI) {
	if err != nil {
		msg := tgbotapi.NewMessage(ChatId, err.Error())
		msg.Text = err.Error()
		if _, err := bot.Send(msg); err != nil {
			log.Println(err)
			return
		}
	} else {
		if commandResult.Choices != nil {
			log.Printf("Command %v Needs to present Choices", commandResult.Name)

			for _, choice := range commandResult.Choices {
				button := tgbotapi.NewInlineKeyboardButtonData(
					choice.Text,
					choice.Command)

				var choiceKeyboard = tgbotapi.NewInlineKeyboardMarkup(tgbotapi.NewInlineKeyboardRow(button))
				msg := tgbotapi.NewMessage(ChatId, commandResult.Message)
				msg.ReplyMarkup = choiceKeyboard
				if _, err := bot.Send(msg); err != nil {
					log.Printf("Failed to present choices: %v", err.Error())
				}
			}

			return
		}
		if commandResult.Image != nil {
			log.Printf("Found Image in  Response: %v", len(commandResult.Image))
			file := tgbotapi.FileBytes{
				Name: "Chart",
				Bytes: commandResult.Image,
			}
			_, err = bot.Send(tgbotapi.NewPhoto(ChatId, file))
			if err != nil {
				log.Printf("Failed to send image: %v", err.Error())
				return
			}
		}

		if len(commandResult.Files) != 0 {
			for _, f := range commandResult.Files {
				file := tgbotapi.FileBytes{
					Name: f.FileName,
					Bytes: f.Data,
				}

				_, err = bot.Send(tgbotapi.NewDocument(ChatId, file))
			}
		}

		msg := tgbotapi.NewMessage(ChatId, commandResult.Message)
		msg.Text = commandResult.Message
		if _, err := bot.Send(msg); err != nil {
			log.Printf("Failed to send Message: %v", err.Error())
			return
		}
	}
}
