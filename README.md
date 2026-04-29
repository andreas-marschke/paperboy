Paperboy
---

![Logo](./assets/BlurLogo.png)

> A Telegram Bot to manage Paperless-NGX Documents via Telegram

## Configuration:

config.json:
```json
{
  "debug": false,
  "bot": {
    "telegram_bot_token": "token",
    "chat_id": "abc"
  }
  "paperless": {
    "url": "https://paperless.host",
    "Token": "abcdefd43db33f"
  }
}
```

 - `debug`: Enable/Disable debug logging
 - `bot.telegram_bot_token`: Token for the bot. You receive this via the [Bot registration process in telegram](https://core.telegram.org/bots/tutorial)
 - `bot.chat_id`: Chat ID to listen for messages. [Link](https://gist.github.com/nafiesl/4ad622f344cd1dc3bb1ecbe468ff9f8a)
 - `paperless.url`: URL to the Paperless Server
 - `paperless.token`: Paperless-NGX API Token as provided by [your Instance](https://docs.paperless-ngx.com/api/)

## Build

Build docker container:
```sh
docker buildx build -t paperless-paperboy/paperboy -f Dockerfile .
```

## Run

Start the container:

```
docker run --rm  paperless-paperboy/paperboy --help
A Telegram Bot to manage Paperless-NGX Documents via Telegram

Usage:
  paperboy [flags]
  paperboy [command]

Available Commands:
  bot         Run the Telegram Bot Service
  completion  Generate the autocompletion script for the specified shell
  help        Help about any command
  query       Send commands from the CLI instead of telegram

Flags:
      --config string   Configuration file path
  -h, --help            help for paperboy

Use "paperboy [command] --help" for more information about a command.
```


## Usage

Interacting with the query interface
```
./paperboy --config config.json query help
Help List of all commands and their arguments:
----------------------------------------------

| Commands may have [optional] values

Command: 'help' - This Help.

Command: 'paperless' - Fetch documents from Paperless
 - 'list <tag>': List Documents by Tag 
 - 'search <query>': Search Paperless-NGX for a document by title or content 
 - 'download <id>[,<id>...]': Download Document 
```

