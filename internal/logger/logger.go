package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func NewLogger(name string) *zap.SugaredLogger {
	var (
		development   bool
		encoding      string
		encoderConfig zapcore.EncoderConfig
	)
	if os.Getenv("ZAP_LOGGER") == "dev" {
		development = true
		encoding = "console"
		encoderConfig = zap.NewDevelopmentEncoderConfig()
	} else {
		development = false
		encoding = "json"
		encoderConfig = zap.NewProductionEncoderConfig()
	}
	config := zap.Config{
		Level:             zap.NewAtomicLevelAt(zap.InfoLevel),
		Development:       development,
		DisableCaller:     false,
		DisableStacktrace: false,
		Sampling:          nil,
		Encoding:          encoding,
		EncoderConfig:     encoderConfig,
		OutputPaths:       []string{"stderr"},
		ErrorOutputPaths:  []string{"stderr"},
		InitialFields:     nil,
	}
	logger, err := config.Build()
	if err != nil {
		panic(err)
	}
	sugar := logger.Sugar()
	defer sugar.Sync()
	return sugar
}
