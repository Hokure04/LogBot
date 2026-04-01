package main

import (
	"LogBot/config"
	"LogBot/logs"
	"LogBot/telegram"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

//TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>

func main() {
	cfg, err := config.LoadConfig("config.json")

	if err != nil {
		log.Fatal("Ошибка при загрузке конфигурации: ", err)
	}

	bot, err := tgbotapi.NewBotAPI(cfg.TelegramBotToken)
	if err != nil {
		log.Fatal("Ошибка при создании бота:", err)
	}
	bot.Debug = false

	log.Printf("Бот авторизован как @%s", bot.Self.UserName)

	commands := []tgbotapi.BotCommand{
		{Command: "start", Description: "Включить получение логов"},
		{Command: "stop", Description: "Выключить получение логов"},
		{Command: "level", Description: "Выбрать уровень логирования"},
		{Command: "help", Description: "Вывести подробную информацию"},
	}

	setCommands := tgbotapi.NewSetMyCommands(commands...)
	if _, err := bot.Request(setCommands); err != nil {
		log.Printf("Не удалось установить команды бота: %v", err)
	}

	subscribers := telegram.NewSubscribers()

	go telegram.ListenCommands(bot, subscribers)
	processor, err := logs.NewProcessor(cfg, bot, subscribers)
	if err != nil {
		log.Fatal("Ошибка при запуске обработчика: ", err)
	}

	processor.Start("logs.log")
}
