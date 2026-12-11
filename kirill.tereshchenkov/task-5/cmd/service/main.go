package main

import (
	"context"
	"fmt"
	"time"

	"github.com/Ministrius/task-5/pkg/conveyer"
	"github.com/Ministrius/task-5/pkg/handlers"
)

func main() {
	pipeline := conveyer.New(8)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")

	ctx, cancel := context.WithCancel(context.Background())
	runResult := make(chan error, 1)
	go func() {
		runResult <- pipeline.Run(ctx)
	}()

	for _, data := range []string{"first", "decorated: second"} {
		if err := pipeline.Send("input", data); err != nil {
			panic(err)
		}
	}

	for i := 0; i < 2; i++ {
		value, err := pipeline.Recv("decorated")
		if err != nil {
			panic(err)
		}
		fmt.Println(value)
	}

	cancel()
	select {
	case err := <-runResult:
		if err != nil {
			panic(err)
		}
	case <-time.After(2 * time.Second):
		panic("pipeline did not stop")
	}
}
