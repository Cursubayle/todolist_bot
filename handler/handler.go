package handler

import (
	"database/sql"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/redis/go-redis/v9"
)

// HandleUpdate is the entry point for handling one Telegram update.
func HandleUpdate(bot *tgbotapi.BotAPI, update tgbotapi.Update, keyboard tgbotapi.InlineKeyboardMarkup, db *sql.DB, redisClient *redis.Client) {
	UserID := update.CallbackQuery.From.ID
	data := update.CallbackData()
	ChatId := update.CallbackQuery.Message.Chat.ID
	callbackID := update.CallbackQuery.ID
	text := update.CallbackQuery.Message.Text

	if update.CallbackQuery == nil || update.CallbackQuery.Message == nil {
		return
	}

	switch data {
	case "task":
		handleAddTask(bot, db, redisClient, UserID, ChatId, data, callbackID, update.CallbackQuery.Message.MessageID)
	case "list":
		handleList(bot, db, UserID)
	case "delete":
		handleDelete(bot, db, UserID)
	default:
		handleDefault(bot, db, redisClient, UserID, ChatId, text)

	}
}
