package handlers

import (
	"context"
	"strings"
	"sync"
)

func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
	var wg sync.WaitGroup

	for _, input := range inputs {
		wg.Add(1)

		go func(input chan string) {
			defer wg.Done()

			processInput(ctx, input, output)
		}(input)
	}

	wg.Wait()

	return nil
}

func processInput(
	ctx context.Context,
	input chan string,
	output chan string,
) {
	for {
		select {
		case <-ctx.Done():
			return

		case data, ok := <-input:
			if !ok {
				return
			}

			if strings.Contains(data, "no multiplexer") {
				continue
			}

			select {
			case <-ctx.Done():
				return

			case output <- data:
			}
		}
	}
}
