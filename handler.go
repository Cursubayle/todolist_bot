package main

import (
	"context"
	"database/sql"
	"log"
	"time"
	"todolist_bot/repository"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

var waitingUsers = make(map[int64]bool)

func handleUpdate(bot *tgbotapi.BotAPI, update tgbotapi.Update, keyboard tgbotapi.ReplyKeyboardMarkup, db *sql.DB) {
	if update.Message == nil {
		return
	}
	message := update.Message
	userID := message.From.ID
	var responce string

	switch update.Message.Text {
	case "task":
		waitingUsers[userID] = true
		responce = "введите новую таску"
	case "list":
		responce = "вот ваш список"
	default:
		if waitingUsers[userID] {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			err := repository.SetTask(ctx, userID, message.Text, db)
			cancel()
			if err != nil {
				log.Printf("save task: %v", err)
				responce = "Не удалось сохранить задачу. Попробуй ещё раз."
			} else {
				delete(waitingUsers, userID)
				responce = "Задача сохранена."
			}
		} else {
			return
		}
	}

	msg := tgbotapi.NewMessage(update.Message.Chat.ID, responce)
	msg.ReplyMarkup = keyboard
	if _, err := bot.Send(msg); err != nil {
		log.Printf("send message: %v", err)
	}
}
