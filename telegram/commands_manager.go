package telegram

import (
	"fmt"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func ListenCommands(bot *tgbotapi.BotAPI, subscribers *Subscribers) {
	updateConfig := tgbotapi.NewUpdate(0)
	updateConfig.Timeout = 60

	updates := bot.GetUpdatesChan(updateConfig)

	for update := range updates {
		if update.Message == nil {
			continue
		}

		chatID := update.Message.Chat.ID
		text := update.Message.Text

		switch text {
		case "/start":
			subscribers.Add(chatID)
			msg := tgbotapi.NewMessage(chatID, "Включено получение логов")
			if _, err := bot.Send(msg); err != nil {
				log.Printf("Ошибка запуска: %v", err)
			}
		case "/stop":
			subscribers.Remove(chatID)
			msg := tgbotapi.NewMessage(chatID, "Получение логов остановлено")
			if _, err := bot.Send(msg); err != nil {
				log.Printf("Ошибка во время остановки: %v", err)
			}
		case "/level":
			keyboard := tgbotapi.NewReplyKeyboard(
				tgbotapi.NewKeyboardButtonRow(
					tgbotapi.NewKeyboardButton(LevelError),
					tgbotapi.NewKeyboardButton(LevelInfo),
					tgbotapi.NewKeyboardButton(LevelDebug),
				),
			)

			msg := tgbotapi.NewMessage(chatID, "Выберите уровень логирования:")
			msg.ReplyMarkup = keyboard

			if _, err := bot.Send(msg); err != nil {
				log.Printf("Ошибка при выборе кнопки: %v", err)
			}

		case LevelError, LevelInfo, LevelDebug:
			subscribers.SetLevel(chatID, text)

			msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("Установлен уровень логирования: %s", text))
			msg.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)

			if _, err := bot.Send(msg); err != nil {
				log.Printf("Ошибка при установке уровня логирования: %v", err)
			}

		case "/help":
			msg := tgbotapi.NewMessage(chatID, helpMessage())
			msg.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)

			if _, err := bot.Send(msg); err != nil {
				log.Printf("Ошибка при выводе help сообщения %v", err)
			}
		default:
			msg := tgbotapi.NewMessage(chatID, "Неизвестная команда, пожалуйста, введите /help для подробной информации")
			msg.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)

			if _, err := bot.Send(msg); err != nil {
				log.Printf("Ошибка при обработке неизвестной команды: %v", err)
			}
		}
	}
}

func helpMessage() string {
	return `Данный бот предназанчен для мониторинга логов из файла logs.log и фильтрации логов по регялярным выражениям из config.json

Доступные команды:
/start - включить получение логов
/stop - остановить получение логов
/level - выбрать уровень логирования
/help - показать подробную информацию


Данный бот также может изменять уровень отслеживаемых логов.
Доступные уровни огирования:
ERROR - сообщения об ошибках
INFO - информационные сообщения
DEBUG - сообщения предназначенные для отладки
`
}
