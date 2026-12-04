package handler

import (
	"database/sql"
	"log"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/redis/go-redis/v9"
)

// HandleUpdate is the entry point for handling one Telegram update.
func HandleUpdate(bot *tgbotapi.BotAPI, update tgbotapi.Update, keyboard tgbotapi.InlineKeyboardMarkup, db *sql.DB, redisClient *redis.Client) {

	if callback := update.CallbackQuery; callback != nil {
		if callback.Message == nil {
			log.Printf("ignore callback without message: callback_id=%s user_id=%d", callback.ID, callback.From.ID)
			return
		}

		UserID := update.CallbackQuery.From.ID
		data := update.CallbackData()
		ChatID := update.CallbackQuery.Message.Chat.ID
		callbackID := update.CallbackQuery.ID
		log.Printf("handle callback: user_id=%d chat_id=%d", UserID, ChatID)
		switch data {
		case "task":
			handleAddTask(bot, db, redisClient, UserID, ChatID, data, callbackID, update.CallbackQuery.Message.MessageID)
		case "list":
			handleList(bot, db, UserID, callbackID, ChatID)
		case "delete":
			handleDelete(bot, db, UserID, callbackID, ChatID)
		default:
			const deleteTaskPrefix = "delete_task:"
			if strings.HasPrefix(data, deleteTaskPrefix) {
				taskID, err := strconv.ParseInt(strings.TrimPrefix(data, deleteTaskPrefix), 10, 64)
				if err != nil {
					log.Printf("parse task ID from delete callback: %v", err)
					if _, callbackErr := bot.Request(tgbotapi.NewCallback(callbackID, "")); callbackErr != nil {
						log.Printf("answer invalid delete callback: %v", callbackErr)
					}
					SendMessage(bot, ChatID, "Не удалось определить задачу для удаления.")
					return
				}
				handleDeleteTask(bot, db, UserID, ChatID, callbackID, update.CallbackQuery.Message.MessageID, taskID, keyboard)
			} else {
				log.Printf("ignore unknown callback: user_id=%d chat_id=%d", UserID, ChatID)
				if _, err := bot.Request(tgbotapi.NewCallback(callbackID, "")); err != nil {
					log.Printf("answer unknown callback: %v", err)
				}
			}
		}
		return
	}

	if message := update.Message; message != nil && message.From != nil {
		userID := message.From.ID
		chatID := message.Chat.ID
		log.Printf("handle message: user_id=%d chat_id=%d text_bytes=%d", userID, chatID, len(message.Text))
		if message.IsCommand() && message.Command() == "start" {
			handleStart(bot, redisClient, userID, chatID, keyboard)
			return
		}
		handleTextMessage(bot, db, redisClient, userID, chatID, message.Text)
		callNewKeyboard(bot, chatID, keyboard)
		return
	}
	if update.Message != nil {
		log.Printf("ignore message without sender: update_id=%d", update.UpdateID)
		return
	}
	log.Printf("ignore unsupported update: update_id=%d", update.UpdateID)
}

func SendMessage(bot *tgbotapi.BotAPI, chatID int64, text string) {
	log.Printf("send message: chat_id=%d text_bytes=%d", chatID, len(text))
	msg := tgbotapi.NewMessage(chatID, text)
	if _, err := bot.Send(msg); err != nil {
		log.Printf("send error message: %v", err)
	} else {
		log.Printf("message sent: chat_id=%d", chatID)
	}
}

func callNewKeyboard(bot *tgbotapi.BotAPI, chatID int64, keyboard tgbotapi.InlineKeyboardMarkup) {
	log.Printf("send main menu: chat_id=%d", chatID)
	msg := tgbotapi.NewMessage(chatID, "Выберите действие:")
	msg.ReplyMarkup = keyboard
	if _, err := bot.Send(msg); err != nil {
		log.Printf("send start menu: %v", err)
	} else {
		log.Printf("main menu sent: chat_id=%d", chatID)
	}
}
