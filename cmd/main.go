package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"

	telegramapi "github.com/go-telegram/bot"

	"familyquest-tgbot/internal/familyquest"
	"familyquest-tgbot/internal/session"
	telegramcontroller "familyquest-tgbot/internal/telegram"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	apiClient := familyquest.NewClient(cfg.APIURL, &http.Client{Timeout: cfg.HTTPTimeout})
	sessionStore := session.NewMemoryStore()
	controller := telegramcontroller.NewController(apiClient, sessionStore)

	telegramBot, err := telegramapi.New(
		cfg.TelegramToken,
		telegramapi.WithDefaultHandler(controller.Handle),
		telegramapi.WithErrorsHandler(func(err error) {
			slog.Error("telegram bot error", slog.Any("error", err))
		}),
	)
	if err != nil {
		log.Fatal(err)
	}

	slog.Info("telegram bot started")
	telegramBot.Start(ctx)
}
