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

func handleAddTask(bot *tgbotapi.BotAPI, db *sql.DB, redisClient *redis.Client, UserID int64, ChatId int64, data string, callbackID string, messageID int) {
	log.Printf("begin add-task dialog: user_id=%d chat_id=%d", UserID, ChatId)
	if _, err := bot.Request(tgbotapi.NewCallback(callbackID, "")); err != nil {
		log.Printf("answer callback query: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	err := repository.SetDialogState(ctx, redisClient, UserID, data)
	cancel()
	if err != nil {
		log.Printf("set dialog state: %v", err)
		SendMessage(bot, ChatId, "Не удалось начать добавление задачи. Попробуй ещё раз.")
		return
	} else {
		log.Printf("set dialog state for user %d to %s", UserID, data)
	}

	edit := tgbotapi.NewEditMessageReplyMarkup(
		ChatId,
		messageID,
		tgbotapi.InlineKeyboardMarkup{
			InlineKeyboard: [][]tgbotapi.InlineKeyboardButton{},
		},
	)
	if _, err := bot.Request(edit); err != nil {
		log.Printf("remove inline keyboard: %v", err)
	} else {
		log.Printf("inline keyboard removed: chat_id=%d message_id=%d", ChatId, messageID)
	}
	SendMessage(bot, ChatId, "Пожалуйста, отправь мне текст задачи, которую хочешь добавить.")
	log.Printf("add-task prompt sent: user_id=%d", UserID)

}
