package conveyer

import "context"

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

func (c *Conveyer) getChannel(name string) chan string {
	channel, exists := c.channels[name]

	if !exists {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}
