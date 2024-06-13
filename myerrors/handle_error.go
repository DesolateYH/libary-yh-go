package myerrors

import (
	"errors"
	"github.com/DesolateYH/libary-yh-go/logger"
	"go.uber.org/zap"
)

func HandleError(err error) {
	var e = &MyError{}
	if errors.As(err, &e) {
		if e.ctx != nil {
			logger.Get().ErrorCtx(e.ctx, e.message,
				zap.Strings("callers", e.stack),
				zap.Any("additional", e.additional),
			)
		} else {
			logger.Get().Error(e.message,
				zap.Strings("callers", e.stack),
				zap.Any("additional", e.additional),
			)
		}
		return
	}

	logger.Get().Error("other error", zap.Error(err))
}
