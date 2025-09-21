package config

import (
	"encoding/json"

	_ "embed"

	"github.com/sirupsen/logrus"
)

//go:embed config.json
var configJson []byte

var Config Data = Data{}

type Data struct {
	Telegram struct {
		BotToken string `json:"bot_token"`
	}
	Server struct {
		Host string `json:"host"`
		Port string `json:"port"`
	}
	Sqlite struct {
		Dsn string `json:"dsn"`
	}
	Front struct {
		Path string `json:"path"`
		URL  string `json:"url"`
	}
}

func init() {

	// load config from json file
	if err := json.Unmarshal(configJson, &Config); err != nil {

		logrus.Fatal("Failed to unmarshal config:", err)
	}
}
