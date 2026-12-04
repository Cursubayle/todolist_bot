package handler

import (
	"context"
	"log"
	"time"
	"todolist_bot/app/repository"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/redis/go-redis/v9"
)

func handleStart(bot *tgbotapi.BotAPI, redisClient *redis.Client, userID, chatID int64, keyboard tgbotapi.InlineKeyboardMarkup) {
	log.Printf("start command: user_id=%d chat_id=%d", userID, chatID)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	err := repository.DeleteDialogState(ctx, redisClient, userID)
	cancel()
	if err != nil {
		log.Printf("clear dialog state on start: %v", err)
		SendMessage(bot, chatID, "Не удалось сбросить состояние диалога. Попробуй ещё раз.")
		return
	}

	callNewKeyboard(bot, chatID, keyboard)
}
