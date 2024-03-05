package myerrors

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
)

type MyError struct {
	message string
	stack   []string
	code    int
	inner   error
}

func (e *MyError) Error() string {
	return fmt.Sprintf("%s (code %d)\n%s", e.message, e.code, strings.Join(e.stack, "\n"))
}

func NewMyError(code int, message string) error {
	stack := getCallers()
	return &MyError{
		message: message,
		code:    code,
		stack:   stack,
	}
}

func (e *MyError) WrapMyError(err error, message string) error {
	return &MyError{
		message: message,
		code:    e.code,
		stack:   e.stack,
		inner:   err,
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
