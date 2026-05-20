package comments

import "sync"

type EventType string

const (
	EventCreated EventType = "created"
	EventUpdated EventType = "updated"
	EventDeleted EventType = "deleted"
)

type Event struct {
	Type      EventType `json:"type"`
	ArticleID int       `json:"articleId"`
	CommentID int       `json:"commentId"`
	Message   string    `json:"message"`
}

type Broker struct {
	mu          sync.Mutex
	subscribers map[int]map[chan Event]struct{}
}

func NewBroker() *Broker {
	return &Broker{
		subscribers: make(map[int]map[chan Event]struct{}),
	}
}

func (b *Broker) Subscribe(articleID int) (<-chan Event, func()) {
	b.mu.Lock()
	defer b.mu.Unlock()

	ch := make(chan Event, 8)
	if _, ok := b.subscribers[articleID]; !ok {
		b.subscribers[articleID] = make(map[chan Event]struct{})
	}
	b.subscribers[articleID][ch] = struct{}{}

	return ch, func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		if subs, ok := b.subscribers[articleID]; ok {
			delete(subs, ch)
			if len(subs) == 0 {
				delete(b.subscribers, articleID)
			}
		}
		close(ch)
	}
}

func (b *Broker) Publish(event Event) {
	b.mu.Lock()
	subs := b.subscribers[event.ArticleID]
	targets := make([]chan Event, 0, len(subs))
	for ch := range subs {
		targets = append(targets, ch)
	}
	b.mu.Unlock()

	for _, ch := range targets {
		select {
		case ch <- event:
		default:
		}
	}
}
