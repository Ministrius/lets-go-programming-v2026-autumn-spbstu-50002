package conveyer

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Ministrius/task-5/pkg/handlers"
)

func TestPipelineDecoratorSendRecv(t *testing.T) {
	p := New(4)
	p.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "output")

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- p.Run(ctx) }()

	if err := p.Send("input", "hello"); err != nil {
		t.Fatal(err)
	}
	got, err := p.Recv("output")
	if err != nil {
		t.Fatal(err)
	}
	if got != "decorated: hello" {
		t.Fatalf("got %q", got)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("Run did not stop")
	}
}

func TestPipelineReturnsHandlerError(t *testing.T) {
	p := New(2)
	p.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "output")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- p.Run(ctx) }()

	if err := p.Send("input", "no decorator"); err != nil {
		t.Fatal(err)
	}

	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "can't be decorated") {
			t.Fatalf("unexpected Run error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Run did not return handler error")
	}

	value, err := p.Recv("output")
	if err != nil {
		t.Fatal(err)
	}
	if value != Undefined {
		t.Fatalf("got %q, want %q", value, Undefined)
	}
}

func TestMissingChannel(t *testing.T) {
	p := New(1)
	if err := p.Send("missing", "value"); err == nil || !strings.Contains(err.Error(), "chan not found") {
		t.Fatalf("unexpected Send error: %v", err)
	}
	if _, err := p.Recv("missing"); err == nil || !strings.Contains(err.Error(), "chan not found") {
		t.Fatalf("unexpected Recv error: %v", err)
	}
}

func TestRecvReturnsUndefinedAfterChannelClosed(t *testing.T) {
	p := New(1)
	p.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "output")

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- p.Run(ctx) }()
	cancel()
	<-done

	got, err := p.Recv("output")
	if err != nil {
		t.Fatal(err)
	}
	if got != Undefined {
		t.Fatalf("got %q, want %q", got, Undefined)
	}
}
