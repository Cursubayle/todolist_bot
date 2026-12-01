package handler

import (
	"context"
	"database/sql"
	"log"
	"time"
	"todolist_bot/repository"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/redis/go-redis/v9"
)

func handleDefault(bot *tgbotapi.BotAPI, db *sql.DB, redisClient *redis.Client, UserID int64, ChatId int64, text string) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	state, err := repository.GetDialogState(ctx, redisClient, UserID)
	cancel()
	if err != nil {
		log.Printf("get dialog state: %v", err)
		msg := tgbotapi.NewMessage(ChatId, "Не удалось получить состояние диалога. Попробуй ещё раз.")
		if _, err := bot.Send(msg); err != nil {
			log.Printf("send error message: %v", err)
		}
		return
	}
	if state == "task" {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		if err := repository.SetTask(ctx, UserID, text, db); err != nil {
			log.Printf("set task: %v", err)
			return
		}
		repository.DeleteDialogState(ctx, redisClient, UserID)
		log.Printf("task added for user %d: %s", UserID, text)
		msg := tgbotapi.NewMessage(ChatId, "Задача успешно добавлена!")
		if _, err := bot.Send(msg); err != nil {
			log.Printf("send confirmation message: %v", err)
		}
		cancel()
	}
}
