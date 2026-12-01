package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"time"
	"todolist_bot/handler"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
)

func main() {
	token := os.Getenv("TODOLIST_TOKEN")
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

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	redisClient := redis.NewClient(&redis.Options{Addr: redisAddr})
	defer redisClient.Close()

	redisCtx, cancelRedis := context.WithTimeout(context.Background(), 5*time.Second)
	err = redisClient.Ping(redisCtx).Err()
	cancelRedis()
	if err != nil {
		log.Fatalf("connect to Redis at %s: %v", redisAddr, err)
	}
	log.Printf("connected to Redis at %s", redisAddr)

	if _, err := bot.Request(tgbotapi.DeleteWebhookConfig{}); err != nil {
		log.Fatalf("delete webhook: %v", err)
	}

	updateConfig := tgbotapi.NewUpdate(0)
	updateConfig.Timeout = 30
	updates := bot.GetUpdatesChan(updateConfig)

	for update := range updates {
		log.Printf("received update %d", update.UpdateID)
		handler.HandleUpdate(bot, update, numericKeyboard, db, redisClient)
	}
}
