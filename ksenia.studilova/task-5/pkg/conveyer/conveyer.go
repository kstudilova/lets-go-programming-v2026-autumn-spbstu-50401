package conveyer

import (
	"context"
	"errors"
)

const undefined = "undefined"

var errChanNotFound = errors.New("chan not found")

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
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

func (c *Conveyer) Send(input string, data string) error {
	channel, exists := c.channels[input]

	if !exists {
		return errChanNotFound
	}

	channel <- data

	return nil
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
