package app

import (
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"gopkg.in/natefinch/lumberjack.v2"
	"os"
	"path/filepath"
)

func initLogger(configPath string) (zerolog.Logger, error) {
	logDir := filepath.Join(filepath.Dir(configPath), "logs")
	if err := os.MkdirAll(logDir, 0700); err != nil {
		return zerolog.Logger{}, err
	}
	writer := &lumberjack.Logger{
		Filename: filepath.Join(logDir, "app.log"),
		MaxSize:  10, MaxBackups: 7, MaxAge: 30, Compress: true,
	}
	logger := zerolog.New(writer).With().Timestamp().Logger()
	if os.Getenv("PRODUCTION") == "false" {
		logger = zerolog.New(zerolog.ConsoleWriter{Out: os.Stderr}).With().Timestamp().Logger()
	}
	log.Logger = logger
	return logger, nil
}
