package main

import (
	"github.com/DesolateYH/libary-yh-go/logger"
	"go.uber.org/zap"
)

func main() {
	logger.Get().Error("asdasd", zap.String("asddas", "asddsadsa"))
	//_, err := client.NewSpannerClient(context.Background(), "")
	//if err != nil {
	//	if errors.Is(err, client.FailToNewSpannerClientError) {
	//		fmt.Println(true)
	//	}
	//	fmt.Println(false)
	//}
	//https://yusank.github.io/posts/macapp-by-go/
}
