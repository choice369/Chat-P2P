package events

import (
	"sync"
	"testing"
)

func TestPublishDeliversToTopicSubscribers(t *testing.T) {
	bus := NewBus()

	var first, second int
	bus.Subscribe(TopicChatUpdated, func(payload any) {
		if payload != "payload" {
			t.Errorf("unexpected payload: %#v", payload)
		}
		first++
	})
	bus.Subscribe(TopicChatUpdated, func(any) { second++ })
	bus.Subscribe(TopicGroupUpdated, func(any) {
		t.Error("handler for another topic must not be called")
	})

	bus.Publish(TopicChatUpdated, "payload")

	if first != 1 || second != 1 {
		t.Fatalf("handler calls = (%d, %d), want (1, 1)", first, second)
	}
}

func TestUnsubscribe(t *testing.T) {
	bus := NewBus()
	calls := 0
	unsubscribe := bus.Subscribe(TopicMessageUpdated, func(any) { calls++ })

	bus.Publish(TopicMessageUpdated, nil)
	unsubscribe()
	unsubscribe() // idempotent
	bus.Publish(TopicMessageUpdated, nil)

	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}
}

func TestSubscribeAll(t *testing.T) {
	bus := NewBus()
	var topics []string
	var payloads []any
	unsubscribe := bus.SubscribeAll(func(topic string, payload any) {
		topics = append(topics, topic)
		payloads = append(payloads, payload)
	})

	bus.Publish(TopicPeerConnected, PeerStatusPayload{PeerID: "peer-1"})
	bus.Publish(TopicChatUpdated, ChatUpdatedPayload{ChatID: "chat-1"})

	if len(topics) != 2 || topics[0] != TopicPeerConnected || topics[1] != TopicChatUpdated {
		t.Fatalf("topics = %#v", topics)
	}
	if payloads[0] != (PeerStatusPayload{PeerID: "peer-1"}) {
		t.Fatalf("payload[0] = %#v", payloads[0])
	}

	unsubscribe()
	bus.Publish(TopicChatUpdated, nil)
	if len(topics) != 2 {
		t.Fatalf("observer called after unsubscribe: %#v", topics)
	}
}

func TestNilHandlersAreSafe(t *testing.T) {
	bus := NewBus()
	unsubscribe := bus.Subscribe(TopicChatUpdated, nil)
	unsubscribe()
	unsubscribeAll := bus.SubscribeAll(nil)
	unsubscribeAll()

	bus.Publish(TopicChatUpdated, nil)
}

func TestUnsubscribeDuringPublishDoesNotDeadlock(t *testing.T) {
	bus := NewBus()
	var unsubscribe func()
	unsubscribe = bus.Subscribe(TopicChatUpdated, func(any) {
		unsubscribe()
		bus.Publish(TopicGroupUpdated, GroupUpdatedPayload{GroupID: "g1"})
	})

	bus.Publish(TopicChatUpdated, nil)
}

func TestConcurrentPublishSubscribe(t *testing.T) {
	bus := NewBus()
	var wg sync.WaitGroup

	for worker := 0; worker < 8; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				unsubscribe := bus.Subscribe(TopicChatUpdated, func(any) {})
				bus.Publish(TopicChatUpdated, ChatUpdatedPayload{ChatID: "chat"})
				unsubscribe()
			}
		}()
	}
	wg.Wait()
}
