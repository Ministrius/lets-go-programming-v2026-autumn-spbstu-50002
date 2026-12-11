package handlers

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestPrefixDecoratorFunc(t *testing.T) {
	input := make(chan string, 2)
	output := make(chan string, 2)
	input <- "hello"
	input <- "decorated: already"
	close(input)

	if err := PrefixDecoratorFunc(context.Background(), input, output); err != nil {
		t.Fatal(err)
	}

	if got := <-output; got != "decorated: hello" {
		t.Fatalf("got %q", got)
	}
	if got := <-output; got != "decorated: already" {
		t.Fatalf("got %q", got)
	}
}

func TestPrefixDecoratorRejectsInput(t *testing.T) {
	input := make(chan string, 1)
	output := make(chan string, 1)
	input <- "please no decorator"
	close(input)

	err := PrefixDecoratorFunc(context.Background(), input, output)
	if err == nil || !strings.Contains(err.Error(), "can't be decorated") {
		t.Fatalf("expected decorator error, got %v", err)
	}
}

func TestSeparatorFunc(t *testing.T) {
	input := make(chan string, 4)
	first := make(chan string, 2)
	second := make(chan string, 2)
	for _, value := range []string{"one", "two", "three", "four"} {
		input <- value
	}
	close(input)

	if err := SeparatorFunc(context.Background(), input, []chan string{first, second}); err != nil {
		t.Fatal(err)
	}

	for _, expected := range []string{"one", "three"} {
		if got := <-first; got != expected {
			t.Fatalf("first output: got %q, want %q", got, expected)
		}
	}
	for _, expected := range []string{"two", "four"} {
		if got := <-second; got != expected {
			t.Fatalf("second output: got %q, want %q", got, expected)
		}
	}
}

func TestMultiplexerFuncFiltersAndWaitsForAllInputs(t *testing.T) {
	first := make(chan string, 2)
	second := make(chan string, 2)
	output := make(chan string, 3)
	first <- "one"
	first <- "no multiplexer"
	second <- "two"
	close(first)
	close(second)

	if err := MultiplexerFunc(context.Background(), []chan string{first, second}, output); err != nil {
		t.Fatal(err)
	}

	got := map[string]bool{<-output: true, <-output: true}
	if !got["one"] || !got["two"] {
		t.Fatalf("unexpected output: %v", got)
	}
}

func TestHandlersStopOnContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	input := make(chan string)
	output := make(chan string)
	done := make(chan error, 1)
	go func() {
		done <- PrefixDecoratorFunc(ctx, input, output)
	}()
	cancel()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("expected context cancellation")
		}
	case <-time.After(time.Second):
		t.Fatal("handler did not stop")
	}
}
