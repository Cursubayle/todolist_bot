package main

import (
	"context"
	"database/sql"
	"log"
	"time"
	"todolist_bot/repository"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

const (
	taskCommand   = "task"
	deleteCommand = "delete"
)

var waitingUsers = make(map[int64]string)

func handleUpdate(bot *tgbotapi.BotAPI, update tgbotapi.Update, keyboard tgbotapi.ReplyKeyboardMarkup, db *sql.DB) {
	if update.Message == nil {
		return
	}
	message := update.Message
	userID := message.From.ID
	var responce string

	log.Printf("received message from user %d: %s status: %s", userID, message.Text, waitingUsers[userID])

	switch update.Message.Text {
	case "task":
		waitingUsers[userID] = taskCommand
		responce = "введите новую таску"

	case "delete":
		delete(waitingUsers, userID)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		tasks, err := repository.GetTasks(ctx, userID, db)
		cancel()
		if err != nil {
			log.Printf("get tasks: %v", err)
			responce = "Не удалось получить список задач."
			break
		}
		if len(tasks) == 0 {
			responce = "Удалять пока нечего."
			break
		}

		rows := make([][]tgbotapi.KeyboardButton, 0, len(tasks))
		for _, task := range tasks {
			rows = append(rows, tgbotapi.NewKeyboardButtonRow(
				tgbotapi.NewKeyboardButton(task),
			))
		}
		waitingUsers[userID] = deleteCommand
		responce = "выберите таску для удаления"

		msg := tgbotapi.NewMessage(update.Message.Chat.ID, responce)
		msg.ReplyMarkup = tgbotapi.NewReplyKeyboard(rows...)
		if _, err := bot.Send(msg); err != nil {
			log.Printf("send message: %v", err)
		}
		return

	case "list":
		delete(waitingUsers, userID)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		tasks, err := repository.GetTasks(ctx, userID, db)
		defer cancel()
		if err != nil {
			log.Printf("get tasks: %v", err)
			responce = "Не удалось получить список задач."
		} else if len(tasks) == 0 {
			responce = "Список задач пуст."
		} else {
			for _, task := range tasks {
				responce += task + " \n"
			}

		}
		responce += "\n\n вот ваш список"
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, responce)
		msg.ReplyMarkup = keyboard

		if _, err := bot.Send(msg); err != nil {
			log.Printf("send message: %v", err)
		}

	default:
		switch waitingUsers[userID] {
		case taskCommand:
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
		case deleteCommand:
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			err := repository.DeleteTask(ctx, userID, message.Text, db)
			cancel()
			if err != nil {
				log.Printf("delete task: %v", err)
				responce = "Не удалось удалить задачу. Попробуй ещё раз."
			} else {
				delete(waitingUsers, userID)
				responce = "Задача удалена."
			}
		default:
			return
		}

		msg := tgbotapi.NewMessage(update.Message.Chat.ID, responce)
		msg.ReplyMarkup = keyboard
		if _, err := bot.Send(msg); err != nil {
			log.Printf("send message: %v", err)
		}
	}
}
