package main

import (
	"context"
	"errors"
	"io"
	"time"

	p "github.com/AlexItDev91/pulsar/internal/protocol"
)

type update struct {
	frame        p.Frame
	reconnecting bool
}
type streamFeed func(context.Context, chan<- update) error
type connection interface {
	source
	Close()
}
type dial func(context.Context) (connection, error)

func localFeed(r source) streamFeed {
	return func(ctx context.Context, out chan<- update) error {
		_, err := forward(ctx, r, out)
		return err
	}
}
func forward(ctx context.Context, r source, out chan<- update) (bool, error) {
	delivered := false
	for {
		f, err := r.Next()
		if err != nil {
			return delivered, err
		}
		select {
		case out <- update{frame: f}:
			delivered = true
		case <-ctx.Done():
			return delivered, ctx.Err()
		}
	}
}

func retryDelay(attempt int) time.Duration {
	return time.Second << attempt
}

func remoteFeed(open dial, delay func(int) time.Duration) streamFeed {
	return func(ctx context.Context, out chan<- update) error {
		const maxEmptyAttempts = 5
		failures := 0
		for ctx.Err() == nil {
			session, err := open(ctx)
			if err != nil {
				return err
			}
			delivered, err := forward(ctx, session, out)
			session.Close()
			if !errors.Is(err, io.EOF) {
				return err
			}
			if delivered {
				failures = 0
			} else {
				failures++
			}
			if failures >= maxEmptyAttempts {
				return err
			}
			select {
			case out <- update{reconnecting: true}:
			case <-ctx.Done():
				return ctx.Err()
			}
			select {
			case <-time.After(delay(max(0, failures-1))):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return ctx.Err()
	}
}
