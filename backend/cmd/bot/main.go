package main

import (
	"context"
	"flag"
	"log"

	"green-trace/internal/bot"
)

func main() {
	var token string
	var dsn string

	flag.StringVar(&token, "token", "", "telegram bot token")
	flag.StringVar(&dsn, "dsn", "", "postgres dsn")
	flag.Parse()

	if token == "" {
		log.Fatal("telegram bot token is required")
	}

	if dsn == "" {
		log.Fatal("postgres dsn is required")
	}

	ctx := context.Background()

	telegramBot, err := bot.New(ctx, token, dsn)
	if err != nil {
		log.Fatal(err)
	}

	if err := telegramBot.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
