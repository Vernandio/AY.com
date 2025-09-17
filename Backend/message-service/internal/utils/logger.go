package utils

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Logger *zap.Logger

// func InitLogger() {
// 	var err error
// 	Logger, err = zap.NewProduction()
// 	if err != nil {
// 		panic(err)
// 	}
// }

func InitLogger() {
	var err error

	godotenv.Load()
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "production" 
	}

	fmt.Println("Environment:", env)

	var logLevel zapcore.Level
	if env == "development" {
		logLevel = zapcore.DebugLevel
	} else {
		logLevel = zapcore.InfoLevel
	}

	encoder := zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig()) 
	writeSyncer := zapcore.NewMultiWriteSyncer(zapcore.AddSync(os.Stdout)) 
	core := zapcore.NewCore(encoder, writeSyncer, logLevel)

	Logger = zap.New(core)
	if err != nil {
		panic(err)
	}
}
