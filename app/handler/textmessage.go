package handler

import (
	"context"
	"database/sql"
	"log"
	"time"
	"todolist_bot/app/repository"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/redis/go-redis/v9"
)

func handleTextMessage(bot *tgbotapi.BotAPI, db *sql.DB, redisClient *redis.Client, UserID int64, ChatID int64, text string) {
	log.Printf("process user text: user_id=%d chat_id=%d text_bytes=%d", UserID, ChatID, len(text))
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	state, err := repository.GetDialogState(ctx, redisClient, UserID)
	cancel()
	if err != nil {
		log.Printf("get dialog state: %v", err)
		msg := tgbotapi.NewMessage(ChatID, "Не удалось получить состояние диалога. Попробуй ещё раз.")
		if _, err := bot.Send(msg); err != nil {
			log.Printf("send error message: %v", err)
		}
		return
	}
	if state == "task" {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := repository.SetTask(ctx, UserID, text, db); err != nil {
			log.Printf("save task failed: user_id=%d: %v", UserID, err)
			SendMessage(bot, ChatID, "Не удалось добавить задачу. Попробуй ещё раз.")
			return
		}
		if err := repository.DeleteDialogState(ctx, redisClient, UserID); err != nil {
			log.Printf("clear dialog state after task save failed: user_id=%d: %v", UserID, err)
		}
		log.Printf("task added: user_id=%d", UserID)
		SendMessage(bot, ChatID, "Задача успешно добавлена!")
		cancel()
	}
}
