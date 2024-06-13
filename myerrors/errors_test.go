package myerrors

import (
	"errors"
	"fmt"
	"github.com/DesolateYH/libary-yh-go/ctx_util"
	. "github.com/smartystreets/goconvey/convey"
	"testing"
)

func TestMyError_Error(t *testing.T) {
	Convey("TestMyError_Error", t, func() {
		Convey("test caller", func() {
			err := NewMyError("test")
			fmt.Println(err.Error())
		})
		Convey("test additional", func() {
			err := NewMyError("test").
				WithAdditional("key1", "value1").
				WithAdditional("key2", []string{"value2", "value3"})
			HandleError(err)
		})
		Convey("test other error", func() {
			err := errors.New("asdasd")
			HandleError(err)
		})
		Convey("when message equal, those errors will equal", func() {
			err := NewMyError("test")
			err2 := NewMyError("test")
			ShouldEqual(err, err2)
		})
		Convey("when message not equal, those errors will not equal", func() {
			err := NewMyError("test")
			err2 := NewMyError("test2")
			ShouldNotEqual(err, err2)
		})
		Convey("when context is not nil", func() {
			ctx := ctx_util.NewBackgroundCtx()
			err := NewMyError("test").WithCtx(ctx)
			HandleError(err)
		})
	})
}
