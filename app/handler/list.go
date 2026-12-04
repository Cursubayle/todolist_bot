package handler

import (
	"context"
	"database/sql"
	"log"
	"time"
	"todolist_bot/app/repository"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func handleList(bot *tgbotapi.BotAPI, db *sql.DB, UserID int64, callbackID string, ChatID int64) {
	log.Printf("list command: user_id=%d chat_id=%d", UserID, ChatID)
	if _, err := bot.Request(tgbotapi.NewCallback(callbackID, "")); err != nil {
		log.Printf("answer callback query: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	tasks, err := repository.GetTasks(ctx, UserID, db)
	if err != nil {
		log.Printf("get tasks: %v", err)
		SendMessage(bot, ChatID, "Не удалось получить список задач.")
		return
	}

	var response string
	if len(tasks) == 0 {
		response = "У вас нет задач."
		SendMessage(bot, ChatID, response)
		return
	}
	log.Printf("send task list: user_id=%d task_count=%d", UserID, len(tasks))
	for _, task := range tasks {
		response += "- " + task.Text + "\n"
	}
	SendMessage(bot, ChatID, response)
}
