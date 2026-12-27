package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"

	"github.com/AndriiPerehinets/TgBOT/internal/bot"
	"github.com/AndriiPerehinets/TgBOT/internal/cli"

	"github.com/joho/godotenv"
)

var logger = log.New(os.Stdout, "Main Log:\t", log.LstdFlags|log.Llongfile)

func main() {
	botToken, dbUrl, maxGoroutines := getEnv()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	defer cancel()

	run(ctx, botToken, dbUrl, maxGoroutines)
}

func run(ctx context.Context, botToken, dbUrl string, maxGoroutines int) {
	var wg sync.WaitGroup
	bot := bot.NewBot(botToken, dbUrl)

	wg.Add(3)
	go func() {
		defer wg.Done()
		cli.RunCMD(ctx, bot)
	}()

	go func() {
		defer wg.Done()
		bot.Fetch(ctx, maxGoroutines)
	}()

	go func() {
		defer wg.Done()
		bot.DeleteOldMessages(ctx)
	}()

	wg.Wait()

	if err := bot.Storage.Close(); err != nil {
		logger.Println("Can't properly close db connection", err)
	}
}

func getEnv() (botToken, dbUrl string, maxGoroutines int) {
	err := godotenv.Load()
	if err != nil {
		logger.Print("Can't find file .env, ", err)
	}

	botToken = os.Getenv("TG_BOT_TOKEN")
	if botToken == "" {
		logger.Fatalln("TG_BOT_TOKEN is uninitialized inside .env file")
	}

	dbUrl = os.Getenv("DB_URL")
	if dbUrl == "" {
		logger.Fatalln("DB_URL is uninitialized, checkout docker-compose.yml")
	}

	maxG := os.Getenv("MAX_GOROUTINES")
	if maxG == "" {
		logger.Fatalln("MAX_GOROUTINES is uninitialized inside .env file")
	}
	if maxGoroutines, err = strconv.Atoi(maxG); err != nil {
		logger.Fatalln("Can't parse maxGoroutines to int type, maxGoroutines must be a number %w", err)
	}

	return botToken, dbUrl, maxGoroutines
}
