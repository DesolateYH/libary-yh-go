package ctx_util

import (
	"context"
	"github.com/DesolateYH/libary-yh-go/logger"
	"github.com/smartystreets/goconvey/convey"
	"go.uber.org/zap"
	"testing"
)

func TestFillTraceID(t *testing.T) {
	convey.Convey("TestFillTraceID", t, func() {
		ctx := context.Background()
		fillTraceIDCtx := FillTraceID(ctx)
		logger.Get().ErrorCtx(fillTraceIDCtx, "test", zap.String("asd", "dsa"))
	})
	convey.Convey("TestNewBackgroundCtx", t, func() {
		ctx := NewBackgroundCtx()
		logger.Get().ErrorCtx(ctx, "test", zap.String("asdd", "dddd"))
	})
}
