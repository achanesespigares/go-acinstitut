package main

import (
	"context"
	"fmt"
	"time"
)

// exercise 4: the cancel, thrown away
func main() {
	ctx, _ := context.WithTimeout(context.Background(), time.Second)
	fmt.Println(ctx.Err())
}
