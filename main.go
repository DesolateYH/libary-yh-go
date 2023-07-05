package main

import (
	"context"
	"fmt"
	"github.com/pkg/errors"
	"libary-yh-go/client"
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
