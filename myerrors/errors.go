package myerrors

import (
	"context"
	"fmt"
	"runtime"
	"strconv"
	"strings"
)

type MyError struct {
	message    string
	stack      []string
	additional map[string]any

	ctx context.Context
}

func (e *MyError) Error() string {
	return fmt.Sprintf("--- err begin\n %s \n %s \n--- err end", e.message, strings.Join(e.stack, "\n"))
}

func (e *MyError) WithCtx(ctx context.Context) *MyError {
	e.ctx = ctx
	return e
}

func (e *MyError) WithAdditional(key string, value any) *MyError {
	e.additional[key] = value
	return e
}

func NewMyError(message string) *MyError {
	var stack = getCallers()
	return &MyError{
		message:    message,
		stack:      stack,
		additional: make(map[string]any),
		ctx:        nil,
	}
}

func getCallers() []string {
	rpc := make([]uintptr, 1)
	frames := make([]string, 0)
	// 防止损耗过多性能， 所以最多往前获取 30 个调用方

	// i 从 2 开始获取，跳过此中间件
	for i := 3; i < 33; i++ {
		layer := runtime.Callers(i, rpc[:])
		if layer < 1 {
			break
		}
		frame, _ := runtime.CallersFrames(rpc).Next()
		// 往上获取调用方到外部依赖为止, 在 web server 层中获取到 handler 层调用方后结束
		if strings.Contains(frame.File, "@") {
			break
		}
		frames = append(frames, frame.File+":"+strconv.Itoa(frame.Line))
	}
	return frames
}
