package logging

import (
	"bootstrap/internal/common/config"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func parseLevel(level string) zapcore.Level {
	var parsedLevel zapcore.Level
	if err := parsedLevel.UnmarshalText([]byte(level)); err != nil {
		return zapcore.InfoLevel
	}

	return parsedLevel
}

func Init() {
	level := parseLevel(config.Settings.LogLevel)

	var logger *zap.Logger
	if config.IsDevelopment() {
		conf := zap.NewDevelopmentConfig()
		conf.Level = zap.NewAtomicLevelAt(level)
		conf.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		logger = zap.Must(conf.Build())
	} else {
		conf := zap.NewProductionConfig()
		conf.Level = zap.NewAtomicLevelAt(level)
		logger = zap.Must(conf.Build())
	}

	zap.ReplaceGlobals(logger)
}

const ProductionFormat = `{"time":"${time_rfc3339_nano}","id":"${id}","remote_ip":"${remote_ip}",` +
	`"host":"${host}","method":"${method}","uri":"${uri}","user_agent":"${user_agent}",` +
	`"status":${status},"error":"${error}","latency":${latency},"latency_human":"${latency_human}"` +
	`,"bytes_in":${bytes_in},"bytes_out":${bytes_out},` +
	`"message": "[${time_rfc3339}] ${status} ${method} ${path} ${latency_human}\n"}` + "\n"

const DevelopmentFormat = `[${time_rfc3339}] ${status} ${method} ${path} ${latency_human}` + "\n"
