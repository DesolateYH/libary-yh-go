package ctx_util

import (
	"context"
	"github.com/DesolateYH/libary-yh-go/consts"
	"github.com/google/uuid"
)

func FillTraceID(ctx context.Context) context.Context {
	return context.WithValue(ctx, consts.TraceID, uuid.New().String())
}

func NewBackgroundCtx() context.Context {
	return FillTraceID(context.Background())
}
