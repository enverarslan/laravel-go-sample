package jobs

import (
	"context"
	"fmt"
	"log/slog"
)

type GreetingWorld struct {
	Message string
}

func (j GreetingWorld) Handle(ctx context.Context) error {
	slog.Info(fmt.Sprintf("Hello %s!", j.Message))
	return nil
}
