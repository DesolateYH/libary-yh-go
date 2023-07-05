package logger

import (
	"go.uber.org/zap"
)

var _logger *zap.Logger

func SyncLog() {
	if _logger != nil {
		err := _logger.Sync()
		if err != nil {
			panic(err)
		}
	}
}

func init() {
	logger, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}
	_logger = logger
}

func Get() *zap.Logger {
	return _logger
}
