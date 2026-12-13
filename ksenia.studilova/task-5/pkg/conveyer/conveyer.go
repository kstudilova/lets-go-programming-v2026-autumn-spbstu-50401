package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefined = "undefined"

var errChanNotFound = errors.New("chan not found")

var errConveyerStopped = errors.New("conveyer stopped")

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	done     chan struct{}
	mu       sync.RWMutex
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		done:     make(chan struct{}),
	}
}

func (c *Conveyer) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input, output string,
) {
	inputChan := c.getChannel(input)
	outputChan := c.getChannel(output)

	handler := func(ctx context.Context) error {
		return fn(ctx, inputChan, outputChan)
	}

	c.handlers = append(c.handlers, handler)
}

func (c *Conveyer) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	inputChan := c.getChannel(input)
	outputChans := c.getChannels(outputs)

	handler := func(ctx context.Context) error {
		return fn(ctx, inputChan, outputChans)
	}

	c.handlers = append(c.handlers, handler)
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	inputChans := c.getChannels(inputs)
	outputChan := c.getChannel(output)

	handler := func(ctx context.Context) error {
		return fn(ctx, inputChans, outputChan)
	}

	c.handlers = append(c.handlers, handler)
}

func (c *Conveyer) Run(ctx context.Context) error {
	workCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	results := make(chan error, len(c.handlers))

	for _, handler := range c.handlers {
		go func(fn func(context.Context) error) {
			err := fn(workCtx)
			results <- err
		}(handler)
	}

	var firstErr error
	remaining := len(c.handlers)
	stopping := false

	for !stopping {
		select {
		case <-workCtx.Done():
			stopping = true

		case err := <-results:
			remaining--

			if err != nil {
				firstErr = err
				stopping = true
			}
		}
	}

	cancel()
	close(c.done)

	for remaining > 0 {
		err := <-results
		remaining--

		if err != nil && firstErr == nil {
			firstErr = err
		}
	}

	c.mu.Lock()

	for _, channel := range c.channels {
		close(channel)
	}

	c.mu.Unlock()

	return firstErr
}

func (c *Conveyer) Send(input string, data string) error {
	channel, exists := c.channels[input]

	if !exists {
		return errChanNotFound
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	select {
	case <-c.done:
		return errConveyerStopped
	default:
	}

	select {
	case <-c.done:
		return errConveyerStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, exists := c.channels[output]

	if !exists {
		return "", errChanNotFound
	}

	data, ok := <-channel

	if !ok {
		return undefined, nil
	}

	return data, nil
}

func (c *Conveyer) getChannel(name string) chan string {
	channel, exists := c.channels[name]

	if !exists {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) getChannels(names []string) []chan string {
	var channels []chan string

	for _, name := range names {
		channel := c.getChannel(name)
		channels = append(channels, channel)
	}

	return channels
}
