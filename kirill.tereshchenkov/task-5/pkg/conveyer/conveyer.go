package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const Undefined = "undefined"

type conveyer interface {
	RegisterDecorator(
		fn func(ctx context.Context, input chan string, output chan string) error,
		input string,
		output string,
	)
	RegisterMultiplexer(
		fn func(ctx context.Context, inputs []chan string, output chan string) error,
		inputs []string,
		output string,
	)
	RegisterSeparator(
		fn func(ctx context.Context, input chan string, outputs []chan string) error,
		input string,
		outputs []string,
	)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

type Conveyer = conveyer

type channelState struct {
	ch     chan string
	mu     sync.RWMutex
	closed bool
}

type handler struct {
	name    string
	fn      func(context.Context) error
	outputs []string
}

type pipeline struct {
	size     int
	mu       sync.RWMutex
	channels map[string]*channelState
	handlers []handler
	started  bool
	runCtx   context.Context
}

func New(size int) Conveyer {
	if size < 0 {
		size = 0
	}

	return &pipeline{
		size:     size,
		channels: make(map[string]*channelState),
	}
}

func (p *pipeline) ensureChannelLocked(id string) *channelState {
	if ch, ok := p.channels[id]; ok {
		return ch
	}

	ch := &channelState{ch: make(chan string, p.size)}
	p.channels[id] = ch
	return ch
}

func (p *pipeline) getChannel(id string) (*channelState, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ch, ok := p.channels[id]
	return ch, ok
}

func (p *pipeline) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	if fn == nil {
		return
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	if p.started {
		panic("conveyer: cannot register handlers after Run has started")
	}

	in := p.ensureChannelLocked(input).ch
	out := p.ensureChannelLocked(output).ch
	p.handlers = append(p.handlers, handler{
		name: "decorator",
		fn: func(ctx context.Context) error {
			return fn(ctx, in, out)
		},
		outputs: []string{output},
	})
}

func (p *pipeline) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	if fn == nil {
		return
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	if p.started {
		panic("conveyer: cannot register handlers after Run has started")
	}

	inputChannels := make([]chan string, len(inputs))
	for i, id := range inputs {
		inputChannels[i] = p.ensureChannelLocked(id).ch
	}
	out := p.ensureChannelLocked(output).ch
	inputIDs := append([]string(nil), inputs...)
	p.handlers = append(p.handlers, handler{
		name: "multiplexer",
		fn: func(ctx context.Context) error {
			return fn(ctx, inputChannels, out)
		},
		outputs: []string{output},
	})
	for _, id := range inputIDs {
		p.ensureChannelLocked(id)
	}
}

func (p *pipeline) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	if fn == nil {
		return
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	if p.started {
		panic("conveyer: cannot register handlers after Run has started")
	}

	in := p.ensureChannelLocked(input).ch
	outputChannels := make([]chan string, len(outputs))
	for i, id := range outputs {
		outputChannels[i] = p.ensureChannelLocked(id).ch
	}
	outputIDs := append([]string(nil), outputs...)
	p.handlers = append(p.handlers, handler{
		name: "separator",
		fn: func(ctx context.Context) error {
			return fn(ctx, in, outputChannels)
		},
		outputs: outputIDs,
	})
}

func (p *pipeline) Send(input string, data string) error {
	ch, ok := p.getChannel(input)
	if !ok {
		return fmt.Errorf("chan not found: %q", input)
	}

	p.mu.RLock()
	runCtx := p.runCtx
	p.mu.RUnlock()

	ch.mu.RLock()
	defer ch.mu.RUnlock()
	if ch.closed {
		return fmt.Errorf("channel %q is closed", input)
	}

	if runCtx == nil {
		ch.ch <- data
		return nil
	}

	if runCtx.Err() != nil {
		return runCtx.Err()
	}

	select {
	case ch.ch <- data:
		return nil
	case <-runCtx.Done():
		return runCtx.Err()
	}
}

func (p *pipeline) Recv(output string) (string, error) {
	ch, ok := p.getChannel(output)
	if !ok {
		return "", fmt.Errorf("chan not found: %q", output)
	}

	value, ok := <-ch.ch
	if !ok {
		return Undefined, nil
	}
	return value, nil
}

func (p *pipeline) producerDone(outputIDs []string, remaining map[string]int, remainingMu *sync.Mutex) {
	remainingMu.Lock()
	defer remainingMu.Unlock()

	for _, id := range outputIDs {
		remaining[id]--
		if remaining[id] == 0 {
			if ch, ok := p.getChannel(id); ok {
				closeChannel(ch)
			}
		}
	}
}

func closeChannel(ch *channelState) {
	ch.mu.Lock()
	defer ch.mu.Unlock()
	if ch.closed {
		return
	}
	close(ch.ch)
	ch.closed = true
}

func (p *pipeline) closeAll() {
	p.mu.RLock()
	channels := make([]*channelState, 0, len(p.channels))
	for _, ch := range p.channels {
		channels = append(channels, ch)
	}
	p.mu.RUnlock()

	for _, ch := range channels {
		closeChannel(ch)
	}
}

func (p *pipeline) Run(ctx context.Context) error {
	if ctx == nil {
		return errors.New("conveyer: context is nil")
	}

	p.mu.Lock()
	if p.started {
		p.mu.Unlock()
		return errors.New("conveyer: Run may only be called once")
	}
	p.started = true
	runCtx, cancel := context.WithCancel(ctx)
	p.runCtx = runCtx
	handlers := append([]handler(nil), p.handlers...)
	p.mu.Unlock()
	defer cancel()

	if ctx.Err() != nil {
		p.closeAll()
		return nil
	}

	remaining := make(map[string]int)
	for _, h := range handlers {
		for _, id := range h.outputs {
			remaining[id]++
		}
	}

	var remainingMu sync.Mutex
	var wg sync.WaitGroup
	errs := make(chan error, len(handlers))

	for i, h := range handlers {
		wg.Add(1)
		go func(index int, current handler) {
			defer wg.Done()

			var handlerErr error
			func() {
				defer func() {
					if recovered := recover(); recovered != nil {
						handlerErr = fmt.Errorf("%s handler panic: %v", current.name, recovered)
					}
				}()
				handlerErr = current.fn(runCtx)
			}()

			p.producerDone(current.outputs, remaining, &remainingMu)
			if handlerErr != nil && runCtx.Err() == nil {
				errs <- fmt.Errorf("%s handler %d: %w", current.name, index, handlerErr)
			}
		}(i, h)
	}

	select {
	case handlerErr := <-errs:
		cancel()
		wg.Wait()
		p.closeAll()
		return handlerErr
	case <-ctx.Done():
		cancel()
		wg.Wait()
		p.closeAll()
		return nil
	}
}
