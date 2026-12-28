// Package events provides the in-process event bus shared between backend
// modules and forwarded to the frontend through Wails.
package events

import "sync"

// Topic names exchanged between backend modules and the frontend.
const (
	TopicPeerDiscovered      = "peer.discovered"
	TopicPeerConnected       = "peer.connected"
	TopicPeerDisconnected    = "peer.disconnected"
	TopicAuthLoggedIn        = "auth.logged_in"
	TopicAuthLoggedOut       = "auth.logged_out"
	TopicChatUpdated         = "chat.updated"
	TopicMessageReceived     = "message.received"
	TopicMessageUpdated      = "message.updated"
	TopicGroupUpdated        = "group.updated"
	TopicFileProgress        = "file.progress"
	TopicFileCompleted       = "file.completed"
	TopicFileFailed          = "file.failed"
	TopicNotificationCreated = "notification.created"
)

// PeerDiscoveredPayload is published on TopicPeerDiscovered.
type PeerDiscoveredPayload struct {
	PeerID  string `json:"peerId"`
	Alias   string `json:"alias"`
	Address string `json:"address"`
}

// PeerStatusPayload is published on TopicPeerConnected and TopicPeerDisconnected.
type PeerStatusPayload struct {
	PeerID string `json:"peerId"`
}

// AuthStatusPayload is published on TopicAuthLoggedIn and TopicAuthLoggedOut.
type AuthStatusPayload struct {
	UserID string `json:"userId"`
}

// ChatUpdatedPayload is published on TopicChatUpdated.
type ChatUpdatedPayload struct {
	ChatID string `json:"chatId"`
}

// MessageUpdatedPayload is published on TopicMessageUpdated.
type MessageUpdatedPayload struct {
	MessageID string `json:"messageId"`
	ChatID    string `json:"chatId"`
	Status    string `json:"status"`
}

// GroupUpdatedPayload is published on TopicGroupUpdated.
type GroupUpdatedPayload struct {
	GroupID string `json:"groupId"`
	Action  string `json:"action"`
}

// FileProgressPayload is published on TopicFileProgress. Producers should
// throttle updates to at most ten per second.
type FileProgressPayload struct {
	TransferID       string  `json:"transferId"`
	Direction        string  `json:"direction"`
	BytesTransferred int64   `json:"bytesTransferred"`
	TotalBytes       int64   `json:"totalBytes"`
	Percent          float64 `json:"percent"`
	Status           string  `json:"status"`
}

// FileCompletedPayload is published on TopicFileCompleted and TopicFileFailed.
type FileCompletedPayload struct {
	TransferID string `json:"transferId"`
	Status     string `json:"status"`
	LocalPath  string `json:"localPath,omitempty"`
	Error      string `json:"error,omitempty"`
}

// Note: TopicMessageReceived carries the Message DTO defined by the message
// module and TopicNotificationCreated carries the Notification DTO defined by
// the notification module. Both use camelCase JSON like the payloads above.

// Handler consumes a single event payload.
type Handler func(payload any)

// Observer receives every published event, regardless of topic. It is used to
// forward backend events to the frontend through Wails.
type Observer func(topic string, payload any)

// Bus is a thread-safe publish/subscribe event bus. Handlers are invoked
// synchronously by Publish, outside of the bus lock.
type Bus struct {
	mu        sync.RWMutex
	nextID    uint64
	handlers  map[string]map[uint64]Handler
	observers map[uint64]Observer
}

// NewBus creates an empty event bus.
func NewBus() *Bus {
	return &Bus{
		handlers:  make(map[string]map[uint64]Handler),
		observers: make(map[uint64]Observer),
	}
}

// Subscribe registers handler for topic and returns an unsubscribe function.
// The unsubscribe function is idempotent.
func (b *Bus) Subscribe(topic string, handler Handler) func() {
	if handler == nil {
		return func() {}
	}

	b.mu.Lock()
	b.nextID++
	id := b.nextID
	if b.handlers[topic] == nil {
		b.handlers[topic] = make(map[uint64]Handler)
	}
	b.handlers[topic][id] = handler
	b.mu.Unlock()

	return func() {
		b.mu.Lock()
		delete(b.handlers[topic], id)
		if len(b.handlers[topic]) == 0 {
			delete(b.handlers, topic)
		}
		b.mu.Unlock()
	}
}

// SubscribeAll registers an observer that receives every event. It returns an
// idempotent unsubscribe function.
func (b *Bus) SubscribeAll(observer Observer) func() {
	if observer == nil {
		return func() {}
	}

	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.observers[id] = observer
	b.mu.Unlock()

	return func() {
		b.mu.Lock()
		delete(b.observers, id)
		b.mu.Unlock()
	}
}

// Publish delivers payload to all handlers registered for topic, then to all
// observers. Handlers may subscribe, unsubscribe or publish re-entrantly.
func (b *Bus) Publish(topic string, payload any) {
	b.mu.RLock()
	registered := b.handlers[topic]
	handlers := make([]Handler, 0, len(registered))
	for _, handler := range registered {
		handlers = append(handlers, handler)
	}
	observers := make([]Observer, 0, len(b.observers))
	for _, observer := range b.observers {
		observers = append(observers, observer)
	}
	b.mu.RUnlock()

	for _, handler := range handlers {
		handler(payload)
	}
	for _, observer := range observers {
		observer(topic, payload)
	}
}
