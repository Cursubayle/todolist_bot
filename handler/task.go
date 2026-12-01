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

func handleAddTask(bot *tgbotapi.BotAPI, db *sql.DB, redisClient *redis.Client, UserID int64, ChatId int64, data string, callbackID string, messageID int) {
	if _, err := bot.Request(tgbotapi.NewCallback(callbackID, "")); err != nil {
		log.Printf("answer callback query: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	err := repository.SetDialogState(ctx, redisClient, UserID, data)
	cancel()
	if err != nil {
		log.Printf("set dialog state: %v", err)
		msg := tgbotapi.NewMessage(ChatId, "Не удалось начать добавление задачи. Попробуй ещё раз.")
		if _, err := bot.Send(msg); err != nil {
			log.Printf("send task prompt: %v", err)
		}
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
	}
	msg := tgbotapi.NewMessage(ChatId, "Введите название задачи.")
	if _, err := bot.Send(msg); err != nil {
		log.Printf("send task prompt: %v", err)
	}

}
