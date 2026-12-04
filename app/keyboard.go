package main

import tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

var numericKeyboard = tgbotapi.NewInlineKeyboardMarkup(
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("Список задач", "list"),
		tgbotapi.NewInlineKeyboardButtonData("Добавить задачу", "task"),
		tgbotapi.NewInlineKeyboardButtonData("Удалить задачу", "delete"),
	),
)
