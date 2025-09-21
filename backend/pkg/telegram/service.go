package telegram

import (
	"go-auth/config"
	"go-auth/pkg/repository"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/sirupsen/logrus"
)

type Telegram struct {
	bot  *tgbotapi.BotAPI
	repo *repository.Repository
}

func NewTelegram(repo *repository.Repository) *Telegram {

	bot, err := tgbotapi.NewBotAPI(config.Config.Telegram.BotToken)
	if err != nil {

		logrus.WithError(err).Fatal("failed to initialize telegram bot")
	}

	return &Telegram{
		bot:  bot,
		repo: repo,
	}
}

func (t *Telegram) Start() {

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := t.bot.GetUpdatesChan(u)
	for update := range updates {

		go t.handleUpdate(update)
	}
}

func (t *Telegram) Stop() {

	t.bot.StopReceivingUpdates()
}
