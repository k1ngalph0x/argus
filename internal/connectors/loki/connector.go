package loki

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/k1ngalph0x/argus/internal/event"
	"github.com/k1ngalph0x/argus/internal/project"
)

type Connector struct {
	projects  *project.Store
	publisher event.Publisher
	patternStore *patternStore
}

func New(pub event.Publisher, projects *project.Store) *Connector {
	return &Connector{
		projects: projects,
		publisher:    pub,
		patternStore: newPatternStore(),
	}
}

type lokiPushPayload struct {
	Streams []struct {
		Stream map[string]string `json:"stream"`
		Values [][]string        `json:"values"`
	} `json:"streams"`
}

func (c *Connector) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read body: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var payload lokiPushPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		http.Error(w, "parse: "+err.Error(), http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	projectID := project.FromContext(r.Context())

	c.processStreams(ctx, payload.Streams, projectID)

	w.WriteHeader(http.StatusNoContent)
}

func (c *Connector) processStreams(ctx context.Context, streams []struct {
	Stream map[string]string `json:"stream"`
	Values [][]string        `json:"values"`
}, projectID string,) {
	for _, stream := range streams {
		service := stream.Stream["service"]
		if service == "" {
			service = stream.Stream["app"]
		}
		if service == "" {
			service = stream.Stream["job"]
		}
		if service == "" {
			continue
		}

		for _, value := range stream.Values {
			if len(value) < 2 {
				continue
			}
			tsNanos, err := strconv.ParseInt(value[0], 10, 64)
			if err != nil {
				continue
			}
			line := value[1]
			ts := time.Unix(0, tsNanos).UTC()

			pattern := extractPattern(line)
			c.patternStore.record(projectID, service, pattern, ts)
		}
	}

	for _, p := range c.patternStore.flushReady() {
		evt := event.IncidentEvent{
		EventID:    uuid.NewString(),
		ProjectID: 	p.projectID,
		Type:       event.TypeLogPattern,
		Service:    p.service,
		Source:     event.SourceLogs,
		Timestamp:  p.firstSeen,
		IngestedAt: time.Now().UTC(),
		Payload: map[string]interface{}{
			"pattern":    p.pattern,
			"count":      p.count,
			"first_seen": p.firstSeen,
			"last_seen":  p.lastSeen,
		},
	}
		if err := c.publisher.Publish(ctx, evt); err != nil {
			fmt.Printf("publish error: %v\n", err)
		}
	}
}

func extractPattern(line string) string {
	line = trimLogPrefix(line)

	var result []rune
	var tokenStart = 0
	chars := []rune(line)
	for i, ch := range chars {
		if ch == ' ' || ch == '\t' || ch == ',' || ch == '=' {
			if tokenStart < i {
				token := string(chars[tokenStart:i])
				result = append(result, []rune(normalizeToken(token))...)
			}
			result = append(result, ch)
			tokenStart = i + 1
		}
	}
	if tokenStart < len(chars) {
		token := string(chars[tokenStart:])
		result = append(result, []rune(normalizeToken(token))...)
	}

	out := string(result)
	if len(out) > 200 {
		out = out[:200] + "..."
	}
	return out
}

func trimLogPrefix(line string) string {
	return line
}

func normalizeToken(t string) string {
	if t == "" {
		return t
	}
	allDigits := true
	for _, r := range t {
		if r < '0' || r > '9' {
			allDigits = false
			break
		}
	}
	if allDigits && len(t) > 0 {
		return "<num>"
	}

	if len(t) == 36 && t[8] == '-' && t[13] == '-' && t[18] == '-' && t[23] == '-' {
		return "<uuid>"
	}

	if isIPv4(t) {
		return "<ip>"
	}

	if len(t) > 1 && (t[0] == '/' || (len(t) > 2 && t[1] == ':')) {
		return "<path>"
	}
	return t
}

func isIPv4(s string) bool {
	dots := 0
	for _, c := range s {
		if c == '.' {
			dots++
		} else if c < '0' || c > '9' {
			return false
		}
	}
	return dots == 3
}

type patternStore struct {
	mu       sync.Mutex
	patterns map[string]*patternState // key: "service|pattern"
	threshold int
	flushAfter time.Duration
}

type patternState struct {
	projectID string
	service   string
	pattern   string
	count     int
	firstSeen time.Time
	lastSeen  time.Time
	flushed   bool
}

func newPatternStore() *patternStore {
	return &patternStore{
		patterns:   make(map[string]*patternState),
		threshold:  10,
		flushAfter: 30 * time.Second,
	}
}

func (p *patternStore) record(projectID, service, pattern string, ts time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()
	key := projectID + "|" + service + "|" + pattern
	state, ok := p.patterns[key]
	if !ok {
		state = &patternState{projectID: projectID, service: service, pattern: pattern, firstSeen: ts}
		p.patterns[key] = state
	}
	state.count++
	state.lastSeen = ts
}

func (p *patternStore) flushReady() []*patternState {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := time.Now()
	var ready []*patternState
	for _, state := range p.patterns {
		if state.flushed {
			continue
		}
		if state.count >= p.threshold || now.Sub(state.firstSeen) >= p.flushAfter {
			ready = append(ready, state)
			state.flushed = true
		}
	}
	return ready
}

func (c *Connector) ListenAndServe(ctx context.Context, addr string) error {
	mux := http.NewServeMux()
	mux.Handle(
	"POST /v1/{token}/loki",
	c.projects.Tokenized(http.HandlerFunc(c.ServeHTTP)),
	)
	mux.Handle(
    "POST /loki/api/v1/push",
    project.Default(http.HandlerFunc(c.ServeHTTP)),
	)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	srv := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	flushTicker := time.NewTicker(30 * time.Second)
	go func() {
		defer flushTicker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-flushTicker.C:
				for _, p := range c.patternStore.flushReady() {
					evt := event.IncidentEvent{
					EventID:    uuid.NewString(),
					ProjectID: 	p.projectID,
					Type:       event.TypeLogPattern,
					Service:    p.service,
					Source:     event.SourceLogs,
					Timestamp:  p.firstSeen,
					IngestedAt: time.Now().UTC(),
					Payload: map[string]interface{}{
						"pattern":    p.pattern,
						"count":      p.count,
						"first_seen": p.firstSeen,
						"last_seen":  p.lastSeen,
					},
				}
					_ = c.publisher.Publish(ctx, evt)
				}
			}
		}
	}()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	fmt.Printf("loki connector listening on %s\n", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}