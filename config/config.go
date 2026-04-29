package config

import (
	"encoding/json"
	"io"
	"os"
)

// Configure the Telegram connection for the bot
type TelegramBotConfig struct {
	Token  string `json:"telegram_bot_token"`
	ChatID string `json:"chat_id"`
}

type PaperlessConfig struct {
	ServerURL string `json:"url"`
	Token string `json:"token"`
}

// Root Config object
type Config struct {
	Debug      bool              `json:"debug"`
	Bot        TelegramBotConfig `json:"bot"`
	Paperless  PaperlessConfig   `json:"paperless"`
}

// Convert config JSON string to Config struct instance.
//
// Example:
//	  {
//	    "telegram_bot_token": "abcdef",
//	    "sgl_api_endpoint": "http://localhost",
//	    "debug": true,
//	    "chat_id": "1234",
//	    "camera": {
//	  	"enabled": false
//	    }
//	  }
func FromJSON(file string) (config Config, err error) {
	var fileHandle *os.File
	fileHandle, err = os.Open(file)
	if err != nil {
		return
	}

	var fileBytes []byte
	fileBytes, err = io.ReadAll(fileHandle)

	if err != nil {
		return
	}

	config = Config{}

	err = json.Unmarshal(fileBytes, &config)

	if err != nil {
		return
	}

	return
}
