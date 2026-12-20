package outbox

import "context"

type Message struct {
	ID      string
	Payload []byte
}

type Repository interface {
	Next(ctx context.Context) (Message, error)
	MarkPublished(ctx context.Context, id string) error
}

type Publisher interface {
	Publish(ctx context.Context, id string, payload []byte) error
}

type Relay struct {
	messages  Repository
	publisher Publisher
}

func NewRelay(messages Repository, publisher Publisher) *Relay {
	return &Relay{messages: messages, publisher: publisher}
}

func (r *Relay) SendNext(ctx context.Context) (bool, error) {
	msg, err := r.messages.Next(ctx)
	if err != nil || msg.ID == "" {
		return false, err
	}
	if err := r.publisher.Publish(ctx, msg.ID, msg.Payload); err != nil {
		return false, err
	}
	return true, r.messages.MarkPublished(ctx, msg.ID)
}
