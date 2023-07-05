package main

import (
	"context"
	"fmt"
	"github.com/DesolateYH/libary-yh-go/client"
	"github.com/pkg/errors"
)

func main() {
	_, err := client.NewSpannerClient(context.Background(), "")
	if err != nil {
		if errors.Is(err, client.FailToNewSpannerClientError) {
			fmt.Println(true)
		}
		fmt.Println(false)
	}
	//https://yusank.github.io/posts/macapp-by-go/
}
