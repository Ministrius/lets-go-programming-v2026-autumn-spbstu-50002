package handlers

import (
	"context"
	"fmt"
	"reflect"
	"strings"
)

const prefix = "decorated: "

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, "no decorator") {
				return fmt.Errorf("can't be decorated: input contains %q", "no decorator")
			}

			if !strings.HasPrefix(data, prefix) {
				data = prefix + data
			}

			select {
			case <-ctx.Done():
				return ctx.Err()
			case output <- data:
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return fmt.Errorf("separator requires at least one output channel")
	}

	index := 0
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case data, ok := <-input:
			if !ok {
				return nil
			}

			select {
			case <-ctx.Done():
				return ctx.Err()
			case outputs[index] <- data:
				index = (index + 1) % len(outputs)
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	if len(inputs) == 0 {
		return nil
	}

	cases := make([]reflect.SelectCase, len(inputs)+1)
	cases[0] = reflect.SelectCase{
		Dir:  reflect.SelectRecv,
		Chan: reflect.ValueOf(ctx.Done()),
	}
	for i, input := range inputs {
		cases[i+1] = reflect.SelectCase{
			Dir:  reflect.SelectRecv,
			Chan: reflect.ValueOf(input),
		}
	}

	openInputs := len(inputs)
	for openInputs > 0 {
		chosen, value, ok := reflect.Select(cases)
		if chosen == 0 {
			return ctx.Err()
		}

		if !ok {
			cases[chosen].Chan = reflect.ValueOf((chan string)(nil))
			openInputs--
			continue
		}

		data := value.String()
		if strings.Contains(data, "no multiplexer") {
			continue
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case output <- data:
		}
	}

	return nil
}
