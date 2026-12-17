// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

package sse

import (
	"fmt"
	"net/http"
	"sync"
)

type Broker struct {
	mu   sync.Mutex
	subs map[chan string]bool
}

func New() *Broker { return &Broker{subs: map[chan string]bool{}} }

func (b *Broker) Publish(msg string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for c := range b.subs {
		select {
		case c <- msg:
		default:
		}
	}
}

func (b *Broker) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming tidak didukung", 500)
		return
	}
	c := make(chan string, 8)
	b.mu.Lock()
	b.subs[c] = true
	b.mu.Unlock()
	defer func() { b.mu.Lock(); delete(b.subs, c); b.mu.Unlock() }()
	w.Header().Set("Content-Type", "text/event-stream")
	f.Flush()
	for {
		select {
		case <-r.Context().Done():
			return
		case m := <-c:
			fmt.Fprintf(w, "data: %s\n\n", m)
			f.Flush()
		}
	}
}
