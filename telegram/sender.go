package telegram

import (
	"fmt"
	"regexp"
	"strconv"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func SendMessage(bot *tgbotapi.BotAPI, chatId int64, message string) error {
	msg := tgbotapi.NewMessage(chatId, message)
	msg.DisableWebPagePreview = true

	_, err := bot.Send(msg)
	if err != nil {
		return fmt.Errorf("Ошибка при отправке сообщения: %w", err)
	}
	return nil
}

func ParseRetryAfter(err error) int {
	reg := regexp.MustCompile(`retry after (\d+)`)
	match := reg.FindStringSubmatch(err.Error())
	if len(match) != 2 {
		return 0
	}

	seconds, convErr := strconv.Atoi(match[1])
	if convErr != nil {
		return 0
	}
	return seconds
}
