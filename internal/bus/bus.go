package bus

import (
	"context"

	"github.com/k1ngalph0x/argus/internal/event"
)


type Bus struct {
	ch chan event.IncidentEvent
}

func New(buffer int) *Bus {
	return &Bus{ch: make(chan event.IncidentEvent, buffer)}
}


func (b *Bus) Publish(ctx context.Context, evt event.IncidentEvent) error {
	select {
	case b.ch <- evt:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}


func (b *Bus) Events() <-chan event.IncidentEvent { return b.ch }