package events

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type Event struct {
	Type string    `json:"type"`
	Data any       `json:"data"`
	Time time.Time `json:"time"`
}

type Broker struct {
	mu      sync.Mutex
	clients map[chan Event]struct{}
}

func NewBroker() *Broker {
	return &Broker{clients: map[chan Event]struct{}{}}
}

func (b *Broker) Publish(eventType string, data any) {
	ev := Event{Type: eventType, Data: data, Time: time.Now().UTC()}
	b.mu.Lock()
	defer b.mu.Unlock()
	log.Printf("[events]\n  action  : publish\n  type    : %s\n  clients : %d", eventType, len(b.clients))
	for ch := range b.clients {
		select {
		case ch <- ev:
		default:
		}
	}
}

func (b *Broker) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	rc := http.NewResponseController(w)
	extendWriteDeadline := func() {
		_ = rc.SetWriteDeadline(time.Now().Add(30 * time.Second))
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	ch := make(chan Event, 32)
	b.mu.Lock()
	b.clients[ch] = struct{}{}
	clientCount := len(b.clients)
	b.mu.Unlock()
	log.Printf("[events]\n  action  : client.connected\n  path    : %s\n  origin  : %s\n  remote  : %s\n  clients : %d", r.URL.Path, r.Header.Get("Origin"), r.RemoteAddr, clientCount)
	extendWriteDeadline()
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()
	defer func() {
		b.mu.Lock()
		delete(b.clients, ch)
		clientCount := len(b.clients)
		b.mu.Unlock()
		close(ch)
		log.Printf("[events]\n  action  : client.disconnected\n  path    : %s\n  remote  : %s\n  clients : %d", r.URL.Path, r.RemoteAddr, clientCount)
	}()
	for {
		select {
		case <-r.Context().Done():
			return
		case ev := <-ch:
			payload, _ := json.Marshal(ev.Data)
			extendWriteDeadline()
			fmt.Fprintf(w, "event: %s\n", ev.Type)
			fmt.Fprintf(w, "data: %s\n\n", payload)
			flusher.Flush()
		case <-time.After(25 * time.Second):
			extendWriteDeadline()
			fmt.Fprint(w, ": keepalive\n\n")
			flusher.Flush()
			log.Printf("[events]\n  action  : keepalive\n  remote  : %s", r.RemoteAddr)
		}
	}
}
