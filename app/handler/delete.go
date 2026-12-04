package handler

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"
	"todolist_bot/app/repository"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func handleDelete(bot *tgbotapi.BotAPI, db *sql.DB, userID int64, callbackID string, chatID int64) {
	log.Printf("open delete menu: user_id=%d chat_id=%d", userID, chatID)
	if _, err := bot.Request(tgbotapi.NewCallback(callbackID, "")); err != nil {
		log.Printf("answer delete callback: %v", err)
	}
	sendDeleteMenu(bot, db, userID, chatID)
}

func sendDeleteMenu(bot *tgbotapi.BotAPI, db *sql.DB, userID, chatID int64) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	tasks, err := repository.GetTasks(ctx, userID, db)
	cancel()
	if err != nil {
		log.Printf("get tasks for deletion: %v", err)
		SendMessage(bot, chatID, "Не удалось получить задачи. Попробуй ещё раз.")
		return
	}
	if len(tasks) == 0 {
		SendMessage(bot, chatID, "У вас нет задач для удаления.")
		return
	}
	log.Printf("build delete menu: user_id=%d task_count=%d", userID, len(tasks))

	rows := make([][]tgbotapi.InlineKeyboardButton, 0, len(tasks))
	for _, task := range tasks {
		callbackData := fmt.Sprintf("delete_task:%d", task.ID)
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(task.Text, callbackData),
		))
	}

	msg := tgbotapi.NewMessage(chatID, "Выберите задачу для удаления:")
	msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(rows...)
	if _, err := bot.Send(msg); err != nil {
		log.Printf("send delete menu: %v", err)
		return
	}
	log.Printf("delete menu sent: user_id=%d chat_id=%d", userID, chatID)
}

func handleDeleteTask(bot *tgbotapi.BotAPI, db *sql.DB, userID, chatID int64, callbackID string, messageID int, taskID int64, keyboard tgbotapi.InlineKeyboardMarkup) {
	log.Printf("delete task requested: user_id=%d task_id=%d", userID, taskID)
	if _, err := bot.Request(tgbotapi.NewCallback(callbackID, "")); err != nil {
		log.Printf("answer task deletion callback: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	err := repository.DeleteTask(ctx, userID, taskID, db)
	cancel()
	if err != nil {
		log.Printf("delete task %d: %v", taskID, err)
		SendMessage(bot, chatID, "Не удалось удалить задачу. Попробуй ещё раз.")
		return
	}

	edit := tgbotapi.NewEditMessageReplyMarkup(
		chatID,
		messageID,
		tgbotapi.InlineKeyboardMarkup{
			InlineKeyboard: [][]tgbotapi.InlineKeyboardButton{},
		},
	)
	if _, err := bot.Request(edit); err != nil {
		log.Printf("remove deleted-task menu: %v", err)
	}

	SendMessage(bot, chatID, "Задача удалена.")
	callNewKeyboard(bot, chatID, keyboard)
	log.Printf("task deleted: user_id=%d task_id=%d", userID, taskID)
}
