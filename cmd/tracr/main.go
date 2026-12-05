package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/Jamels/tracr/internal/cli"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	os.Exit(cli.Execute(ctx))
}
