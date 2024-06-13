package logger

import (
	"context"
	"github.com/DesolateYH/libary-yh-go/consts"
	"go.uber.org/zap"
)

type WarpLogger struct {
	*zap.Logger
}

var _logger *WarpLogger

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
	_logger = &WarpLogger{
		Logger: logger,
	}
}

func Get() *WarpLogger {
	return _logger
}

func (w *WarpLogger) ErrorCtx(ctx context.Context, msg string, fields ...zap.Field) {
	traceID := ctx.Value(consts.TraceID)
	fields = append(fields, zap.String("trace_id", traceID.(string)))
	w.Error(msg, fields...)
}
