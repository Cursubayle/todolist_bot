package main

import tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

func newKeyboard() tgbotapi.ReplyKeyboardMarkup {
	row := tgbotapi.NewKeyboardButtonRow(
		tgbotapi.NewKeyboardButton("task"),
		tgbotapi.NewKeyboardButton("list"),
		tgbotapi.NewKeyboardButton("delete"),
	)

	return tgbotapi.NewReplyKeyboard(row)
}
