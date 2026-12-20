package outbox_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Retry33/software-design/vyshmarket/internal/platform/outbox"
)

type fakeStore struct {
	message          outbox.Message
	marked           string
	readErr, markErr error
}

func (s *fakeStore) Next(context.Context) (outbox.Message, error) {
	return s.message, s.readErr
}

func (s *fakeStore) MarkPublished(_ context.Context, id string) error {
	if s.markErr != nil {
		return s.markErr
	}
	s.marked = id
	return nil
}

type spyPublisher struct {
	sent []outbox.Message
	err  error
}

func (p *spyPublisher) Publish(_ context.Context, id string, payload []byte) error {
	p.sent = append(p.sent, outbox.Message{ID: id, Payload: payload})
	return p.err
}

func TestSendNext(t *testing.T) {
	failure := errors.New("failure")
	cases := []struct {
		name                string
		id                  string
		readErr, publishErr error
		sent                int
		marked              string
	}{
		{"nothing pending", "", nil, nil, 0, ""},
		{"read failed", "order", failure, nil, 0, ""},
		{"publish failed", "order", nil, failure, 1, ""},
		{"confirmed", "order", nil, nil, 1, "order"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeStore{message: outbox.Message{ID: tc.id}, readErr: tc.readErr}
			publisher := &spyPublisher{err: tc.publishErr}
			processed, err := outbox.NewRelay(store, publisher).SendNext(t.Context())
			failed := tc.readErr != nil || tc.publishErr != nil
			if (err != nil) != failed || processed != (tc.marked != "") || len(publisher.sent) != tc.sent || store.marked != tc.marked {
				t.Fatalf("processed %t, err %v, sent %d, marked %q", processed, err, len(publisher.sent), store.marked)
			}
		})
	}
}

func TestLostMarkRepeatsExactlyTheSameMessage(t *testing.T) {
	msg := outbox.Message{ID: "order-1", Payload: []byte("body")}
	store := &fakeStore{message: msg, markErr: errors.New("commit failed")}
	publisher := &spyPublisher{}
	relay := outbox.NewRelay(store, publisher)
	if _, err := relay.SendNext(t.Context()); !errors.Is(err, store.markErr) {
		t.Fatalf("got %v, want commit error", err)
	}
	store.markErr = nil
	if _, err := relay.SendNext(t.Context()); err != nil {
		t.Fatal(err)
	}
	if store.marked != msg.ID || len(publisher.sent) != 2 {
		t.Fatalf("marked %q, sent %v", store.marked, publisher.sent)
	}
	for _, sent := range publisher.sent {
		if sent.ID != msg.ID || string(sent.Payload) != string(msg.Payload) {
			t.Fatalf("message changed: %v", sent)
		}
	}
}
