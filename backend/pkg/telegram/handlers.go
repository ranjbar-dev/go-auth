package telegram

import (
	"database/sql"
	"fmt"
	"go-auth/config"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/sirupsen/logrus"
)

func (t *Telegram) handleUpdate(update tgbotapi.Update) {

	if update.Message != nil {

		t.handleMessage(update.Message)
	} else if update.CallbackQuery != nil {

		t.handleCallbackQuery(update.CallbackQuery)
	}
}

func (t *Telegram) handleMessage(message *tgbotapi.Message) {

	_, err := t.repo.FindUser(message.From.ID)
	if err == sql.ErrNoRows {

		err = t.repo.CreateUser(message.From.ID, fmt.Sprintf("%s %s", message.From.FirstName, message.From.LastName), message.From.UserName, time.Now().Unix())
		if err != nil {

			logrus.WithError(err).Error("Error creating user")
		}
	} else if err != nil {

		logrus.WithError(err).Error("Error finding user")
	}

	switch message.Command() {
	case "start":
		t.handleStartCommand(message)
	default:
		if message.Text != "" {
			t.handleTextMessage(message)
		}
	}
}

func (t *Telegram) handleStartCommand(message *tgbotapi.Message) {

	// Create inline keyboard with Web App button
	webAppButton := tgbotapi.InlineKeyboardButton{
		Text: "🚀 Open Mini App",
		LoginURL: &tgbotapi.LoginURL{
			URL:                config.Config.Front.URL,
			BotUsername:        t.bot.Self.UserName,
			ForwardText:        "authenticator",
			RequestWriteAccess: true,
		},
	}

	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(webAppButton),
	)

	welcomeText := fmt.Sprintf(`👋 Welcome to the Mini App Bot!

Hello %s! This bot provides access to our web application through Telegram's Mini App feature.

Click the button below to open the Mini App:`, message.From.FirstName)

	msg := tgbotapi.NewMessage(message.Chat.ID, welcomeText)
	msg.ReplyMarkup = keyboard
	msg.ParseMode = "Markdown"

	if _, err := t.bot.Send(msg); err != nil {
		logrus.WithError(err).Error("Error sending start message")
	}
}

func (t *Telegram) handleTextMessage(message *tgbotapi.Message) {

	// echo the message with a suggestion to use the Mini App
	responseText := fmt.Sprintf(`You said: "%s"

💡 For a better experience, try our Mini App! Use /start to open it.`, message.Text)

	msg := tgbotapi.NewMessage(message.Chat.ID, responseText)
	msg.ReplyToMessageID = message.MessageID

	if _, err := t.bot.Send(msg); err != nil {
		logrus.WithError(err).Error("Error sending text response")
	}
}

func (t *Telegram) handleCallbackQuery(callbackQuery *tgbotapi.CallbackQuery) {

	// Handle callback queries if needed
	callback := tgbotapi.NewCallback(callbackQuery.ID, "")
	if _, err := t.bot.Request(callback); err != nil {

		logrus.WithError(err).Error("Error answering callback query")
	}
}
