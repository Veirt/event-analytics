package config

import (
	"log/slog"
	"os"

	"github.com/spf13/viper"
)

func NewViper() *viper.Viper {
	config := viper.New()

	config.SetConfigName("config")
	config.SetConfigType("toml")
	config.AddConfigPath("./")
	err := config.ReadInConfig()

	if err != nil {
		slog.Error("viper: error when loading config file", "err", err)
		os.Exit(1)
	}

	return config
}
