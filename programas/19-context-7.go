package main

import (
	"context"
	"errors"
	"fmt"
)

var ErrSeVa = errors.New("el cliente se ha ido")

func main() {
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(ErrSeVa)
	fmt.Println(ctx.Err())
	fmt.Println(context.Cause(ctx))
	fmt.Println(errors.Is(context.Cause(ctx), ErrSeVa))
}
