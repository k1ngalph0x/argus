package logs

import (
	"regexp"
	"sync"
	"time"
)

type Pattern struct {
	Template  string    `json:"template"`
	Count     int       `json:"count"`
	Service   string    `json:"service"`
	Level     string    `json:"level"`
	FirstSeen time.Time `json:"first_seen"`
	LastSeen  time.Time `json:"last_seen"`
	Example   string    `json:"example"`
}

type Extractor struct {
	mu       sync.Mutex
	patterns map[string]*Pattern //service|level|template
}

func NewExtractor() *Extractor {
	return &Extractor{patterns: make(map[string]*Pattern)}
}

var (
	reNumber = regexp.MustCompile(`\b\d+\b`)
	reUUID   = regexp.MustCompile(`\b[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}\b`)
	reHex    = regexp.MustCompile(`\b0x[0-9a-fA-F]+\b`)
	reIP     = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}(?::\d+)?\b`)
	reQuoted = regexp.MustCompile(`"[^"]*"|'[^']*'`)
	rePath   = regexp.MustCompile(`/[a-zA-Z0-9_/\-.]+`)
)

func templateize(line string) string {
	t := line
	t = reUUID.ReplaceAllString(t, "<UUID>")
	t = reIP.ReplaceAllString(t, "<IP>")
	t = reHex.ReplaceAllString(t, "<HEX>")
	t = reQuoted.ReplaceAllString(t, "<STR>")
	t = rePath.ReplaceAllString(t, "<PATH>")
	t = reNumber.ReplaceAllString(t, "<N>")
	return t
}

func (e *Extractor) Ingest(service, level, line string, ts time.Time) string {
	template := templateize(line)
	key := service + "|" + level + "|" + template

	e.mu.Lock()
	defer e.mu.Unlock()

	p, exists := e.patterns[key]
	if !exists {
		e.patterns[key] = &Pattern{
			Template:  template,
			Service:   service,
			Level:     level,
			Count:     1,
			FirstSeen: ts,
			LastSeen:  ts,
			Example:   line,
		}
		return key
	}
	p.Count++
	if ts.Before(p.FirstSeen) {
		p.FirstSeen = ts
	}
	if ts.After(p.LastSeen) {
		p.LastSeen = ts
	}
	return key
}

func (e *Extractor) FlushAndReset() []Pattern {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]Pattern, 0, len(e.patterns))
	for _, p := range e.patterns {
		out = append(out, *p)
	}
	e.patterns = make(map[string]*Pattern)
	return out
}