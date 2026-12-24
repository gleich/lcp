package cache

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"go.mattglei.ch/lcp/internal/auth"
	"go.mattglei.ch/lcp/internal/util"
)

// Endpoints registers the routes for the cache. Any custom MarshalResponse must be set before this is
// called as the initial response body is created here.
func (c *Cache[T]) Endpoints(mux *http.ServeMux) {
	c.Mutex.Lock()
	c.refreshBody()
	c.Mutex.Unlock()

	mux.Handle(fmt.Sprintf("GET /%s", c.instance), c)
	mux.HandleFunc(fmt.Sprintf("/%s/stream", c.instance), c.ServeStream)
}

func (c *Cache[T]) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !auth.IsAuthorized(c.Logger, w, r) {
		return
	}
	c.Mutex.RLock()
	body := c.body
	c.Mutex.RUnlock()
	if len(body) == 0 {
		util.InternalServerError(
			w,
			errors.New("empty response body"),
			c.Logger,
			"no response body available",
		)
		return
	}
	w.Header().Set("content-type", "application/json")
	_, err := w.Write(body)
	if err != nil {
		util.InternalServerError(w, err, c.Logger, "failed to write data to request")
		return
	}
}

func (c *Cache[T]) ServeStream(w http.ResponseWriter, r *http.Request) {
	// we globally set the write timeout to 20 seconds, but for SSE we want to disable this
	if rc := http.NewResponseController(w); rc != nil {
		err := rc.SetWriteDeadline(time.Now().Add(time.Hour * 24))
		if err != nil {
			return
		}
	}

	auth.SetCorsPolicy(w, r)
	w.Header().Set("content-type", "text/event-stream")
	w.Header().Set("cache-control", "no-cache")
	w.Header().Set("connection", "keep-alive")
	w.Header().Set("x-accel-buffering", "no")

	flusher, ok := w.(http.Flusher)
	if !ok {
		util.InternalServerError(
			w,
			errors.New("creating flusher"),
			c.Logger,
			"failed to create flusher",
		)
		return
	}

	// telling client how long to wait before reconnecting
	_, err := w.Write([]byte("retry: 5000\n\n"))
	if err != nil {
		util.InternalServerError(w, err, c.Logger, "failed to write reconnection time")
		return
	}
	flusher.Flush()

	// add connection to connections pool
	channel := make(chan string, 8)
	c.connectionsMutex.Lock()
	c.connections[channel] = struct{}{}
	c.connectionsMutex.Unlock()

	// remove connection from connection pool when done
	defer func() {
		c.connectionsMutex.Lock()
		delete(c.connections, channel)
		c.connectionsMutex.Unlock()
	}()

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			_, err := fmt.Fprintf(w, ": heartbeat\n\n")
			if err != nil {
				util.InternalServerError(w, err, c.Logger, "failed to write heartbeat")
				return
			}
			flusher.Flush()
		case frame, ok := <-channel:
			if !ok {
				return
			}
			_, err = fmt.Fprintf(w, "event: message\ndata: %s\n\n", frame)
			if err != nil {
				util.InternalServerError(w, err, c.Logger, "writing data")
				return
			}
			flusher.Flush()
		}
	}
}
