package myerrors

import (
	"reflect"
	"runtime"
	"strconv"
	"strings"

	jsoniter "github.com/json-iterator/go"

	"github.com/pkg/errors"
)

type scene struct {
	// for custom fields
	fields map[string]interface{}
}

func Field(name string, value any) SceneOption {
	return func(scene *scene) {
		if scene.fields == nil {
			scene.fields = make(map[string]any)
		}
		v := reflect.ValueOf(value)
		if v.Kind() == reflect.Struct {
			jsonValue, err := jsoniter.MarshalToString(value)
			if err == nil {
				scene.fields[name] = jsonValue
				return
			}
		}
		scene.fields[name] = value
	}
}

func (s scene) Fields() map[string]any {
	return s.fields
}

type SceneOption func(scene *scene)

func WrapError(err error, sceneOptions ...SceneOption) error {
	var scene scene
	for _, option := range sceneOptions {
		option(&scene)
	}
	stack := getStack()
	return errors.WithMessagef(err, "\n- custom fields: %v;\n- stack: %s;\n- raw_error", scene.Fields(), stack)
}

func getStack() []string {
	rpc := make([]uintptr, 1)
	frames := make([]string, 0)
	// 防止损耗过多性能， 所以最多往前获取 30 个调用方

	// i 从 2 开始获取，跳过此中间件
	for i := 2; i < 33; i++ {
		layer := runtime.Callers(i, rpc[:])
		if layer < 1 {
			break
		}
		frame, _ := runtime.CallersFrames(rpc).Next()
		// 往上获取调用方到外部依赖为止, 在 web server 层中获取到 handler 层调用方后结束
		if strings.Contains(frame.File, "@") && !strings.Contains(frame.File, "library-yh-go") {
			break
		}
		frames = append(frames, frame.File+":"+strconv.Itoa(frame.Line))
	}
	return frames
}
