package main

import (
	"context"
	"fmt"
	"time"
)

// ejercicio 4: el cancel, tirado
func main() {
	ctx, _ := context.WithTimeout(context.Background(), time.Second)
	fmt.Println(ctx.Err())
}
