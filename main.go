package main

import (
	"database/sql"
	"log"
	"os"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	token := "9126197432:AAGf-LQL8SjmXFU1vy9Pm8klifIThaa2Y2E"
	if token == "" {
		log.Fatal("TODOLIST_TOKEN is required")
	}

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatal(err)
	}
	databaseURL := "postgres://todolist:todolist@localhost:5432/todolist?sslmode=disable"
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	log.Println("connected to PostgreSQL")

	updateConfig := tgbotapi.NewUpdate(0)

	updateConfig.Timeout = 30
	keyboard := newKeyboard()
	updates := bot.GetUpdatesChan(updateConfig)
	for update := range updates {
		handleUpdate(bot, update, keyboard, db)
	}
}
