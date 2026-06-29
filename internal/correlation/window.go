package correlation

import (
	"encoding/json"
	"sort"
	"sync"
	"time"

	"github.com/cockroachdb/pebble"
)

const (
	windowDuration  = 4*time.Hour + 5*time.Minute
	gcInterval      = 60 * time.Second
)

type Window struct {
	mu     sync.RWMutex
	events []IncidentEvent
	db     *pebble.DB
	stop   chan struct{}
}


func NewWindow(dbPath string) (*Window, error) {
	db, err := pebble.Open(dbPath, &pebble.Options{})
	if err != nil {
		return nil, err
	}

	w := &Window{
		events: make([]IncidentEvent, 0, 10000),
		db:     db,
		stop:   make(chan struct{}),
	}

	if err := w.restore(); err != nil {
		return nil, err
	}

	go w.gcLoop()

	return w, nil
}


func (w *Window) Append(event IncidentEvent) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.events = append(w.events, event)

	bytes, _ := json.Marshal(event)
	return w.db.Set([]byte(event.EventID), bytes, pebble.Sync)
}

func (w *Window) Snapshot(since time.Time, filter func(IncidentEvent) bool) []IncidentEvent {
	w.mu.RLock()
	defer w.mu.RUnlock()

	var result []IncidentEvent
	for _, e := range w.events {
		if e.Timestamp.Before(since) {
			continue
		}
		if filter == nil || filter(e) {
			result = append(result, e)
		}
	}
	return result
}

func (w *Window) EventsByService(service string, dur time.Duration) []IncidentEvent {
	since := time.Now().Add(-dur)
	return w.Snapshot(since, func(e IncidentEvent) bool {
		return e.Service == service
	})
}

func (w *Window) MetricSamples(service, metricName string, dur time.Duration) []MetricSample {
	events := w.EventsByService(service, dur)
	var samples []MetricSample
	for _, e := range events {
		if e.Type != "metric" {
			continue
		}
		bytes, _ := json.Marshal(e.Payload)
		var s MetricSample
		if err := json.Unmarshal(bytes, &s); err == nil && s.MetricName == metricName {
			samples = append(samples, s)
		}
	}
	sort.Slice(samples, func(i, j int) bool {
		return events[i].Timestamp.Before(events[j].Timestamp)
	})
	return samples
}

func (w *Window) RecentDeploys(dur time.Duration, services map[string]bool) []DeployEvent {
	since := time.Now().Add(-dur)
	events := w.Snapshot(since, func(e IncidentEvent) bool {
		if e.Type != "deploy" {
			return false
		}
		if services == nil {
			return true
		}
		return services[e.Service]
	})

	var deploys []DeployEvent
	for _, e := range events {
		bytes, _ := json.Marshal(e.Payload)
		var d DeployEvent
		if err := json.Unmarshal(bytes, &d); err == nil {
			deploys = append(deploys, d)
		}
	}
	return deploys
}

func (w *Window) LogPatternsByServices(services map[string]bool, dur time.Duration, topN int) []LogPatternWithService {
	since := time.Now().Add(-dur)
	events := w.Snapshot(since, func(e IncidentEvent) bool {
		if e.Type != "log_pattern" {
			return false
		}
		return services == nil || services[e.Service]
	})

	var patterns []LogPatternWithService
	for _, e := range events {
		bytes, _ := json.Marshal(e.Payload)
		var p LogPattern
		if err := json.Unmarshal(bytes, &p); err == nil {
			patterns = append(patterns, LogPatternWithService{
				Pattern:   p.Pattern,
				Service:   e.Service,
				Count:     p.Count,
				FirstSeen: p.FirstSeen,
			})
		}
	}

	sort.Slice(patterns, func(i, j int) bool {
		return patterns[i].Count > patterns[j].Count
	})

	if len(patterns) > topN {
		return patterns[:topN]
	}
	return patterns
}

func (w *Window) gcLoop() {
	ticker := time.NewTicker(gcInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			w.gc()
		case <-w.stop:
			return
		}
	}
}

func (w *Window) gc() {
	w.mu.Lock()
	defer w.mu.Unlock()

	cutoff := time.Now().Add(-windowDuration)

	cutIdx := 0
	for i, e := range w.events {
		if e.Timestamp.After(cutoff) {
			cutIdx = i
			break
		}
		_ = w.db.Delete([]byte(e.EventID), pebble.NoSync)
		cutIdx = i + 1
	}

	if cutIdx > 0 {
		w.events = w.events[cutIdx:]
	}
}

func (w *Window) restore() error {
	iter, err := w.db.NewIter(nil)
	if err != nil {
		return err
	}
	defer iter.Close()

	cutoff := time.Now().Add(-windowDuration)

	for iter.First(); iter.Valid(); iter.Next() {
		var e IncidentEvent
		if err := json.Unmarshal(iter.Value(), &e); err != nil {
			continue
		}

		if e.Timestamp.After(cutoff) {
			w.events = append(w.events, e)
		} else {
			_ = w.db.Delete(iter.Key(), pebble.NoSync)
		}
	}

	sort.Slice(w.events, func(i, j int) bool {
		return w.events[i].Timestamp.Before(w.events[j].Timestamp)
	})

	return nil
}

func (w *Window) RecentDeploysBefore(projectID string, anchor time.Time, dur time.Duration, services map[string]bool) []DeployEvent {
	w.mu.RLock()
	defer w.mu.RUnlock()

	since := anchor.Add(-dur)
	var deploys []DeployEvent
	for _, e := range w.events {
		if e.ProjectID != projectID || e.Type != "deploy" {
			continue
		}
		if e.Timestamp.Before(since) || e.Timestamp.After(anchor) {
			continue
		}
		if services != nil && !services[e.Service] {
			continue
		}
		bytes, _ := json.Marshal(e.Payload)
		var d DeployEvent
		if err := json.Unmarshal(bytes, &d); err == nil {
			deploys = append(deploys, d)
		}
	}
	return deploys
}

func (w *Window) LogPatternsBefore(projectID string, anchor time.Time, services map[string]bool, dur time.Duration, topN int) []LogPatternWithService {
	w.mu.RLock()
	defer w.mu.RUnlock()

	since := anchor.Add(-dur)
	var patterns []LogPatternWithService
	for _, e := range w.events {
		if e.ProjectID != projectID || e.Type != "log_pattern" {
			continue
		}
		if e.Timestamp.Before(since) || e.Timestamp.After(anchor) {
			continue
		}
		if services != nil && !services[e.Service] {
			continue
		}
		bytes, _ := json.Marshal(e.Payload)
		var p LogPattern
		if err := json.Unmarshal(bytes, &p); err == nil {
			patterns = append(patterns, LogPatternWithService{
				Pattern: p.Pattern, 
				Service: e.Service, 
				Count: p.Count, 
				FirstSeen: p.FirstSeen,
			})
		}
	}
	sort.Slice(patterns, func(i, j int) bool { return patterns[i].Count > patterns[j].Count })
	if len(patterns) > topN {
		return patterns[:topN]
	}
	return patterns
}

func (w *Window) MetricSamplesBefore(projectID string, anchor time.Time, service, metricName string, dur time.Duration) []MetricSample {
	w.mu.RLock()
	defer w.mu.RUnlock()

	since := anchor.Add(-dur)
	var samples []MetricSample
	for _, e := range w.events {
		if e.ProjectID != projectID || e.Type != "metric" || e.Service != service {
			continue
		}
		if e.Timestamp.Before(since) || e.Timestamp.After(anchor) {
			continue
		}
		bytes, _ := json.Marshal(e.Payload)
		var s MetricSample
		if err := json.Unmarshal(bytes, &s); err == nil && s.MetricName == metricName {
			samples = append(samples, s)
		}
	}
	return samples
}

func (w *Window) RecentDeploysAround(anchor time.Time, preWindow, postWindow time.Duration, services map[string]bool) []DeployEvent {
	w.mu.RLock()
	defer w.mu.RUnlock()

	earliest := anchor.Add(-preWindow)
	latest := anchor.Add(postWindow)
	var deploys []DeployEvent
	for _, e := range w.events {
		if e.Type != "deploy" {
			continue
		}
		if e.Timestamp.Before(earliest) || e.Timestamp.After(latest) {
			continue
		}
		if services != nil && !services[e.Service] {
			continue
		}
		bytes, _ := json.Marshal(e.Payload)
		var d DeployEvent
		if err := json.Unmarshal(bytes, &d); err == nil {
			deploys = append(deploys, d)
		}
	}
	return deploys
}

func (w *Window) LogPatternsAround(anchor time.Time, services map[string]bool, preWindow, postWindow time.Duration, topN int) []LogPatternWithService {
	w.mu.RLock()
	defer w.mu.RUnlock()

	earliest := anchor.Add(-preWindow)
	latest := anchor.Add(postWindow)
	var patterns []LogPatternWithService
	for _, e := range w.events {
		if e.Type != "log_pattern" {
			continue
		}
		if e.Timestamp.Before(earliest) || e.Timestamp.After(latest) {
			continue
		}
		if services != nil && !services[e.Service] {
			continue
		}
		bytes, _ := json.Marshal(e.Payload)
		var p LogPattern
		if err := json.Unmarshal(bytes, &p); err == nil {
			patterns = append(patterns, LogPatternWithService{
				Pattern:   p.Pattern,
				Service:   e.Service,
				Count:     p.Count,
				FirstSeen: p.FirstSeen,
			})
		}
	}
	sort.Slice(patterns, func(i, j int) bool {
		return patterns[i].Count > patterns[j].Count
	})
	if len(patterns) > topN {
		return patterns[:topN]
	}
	return patterns
}

func (w *Window) MetricSamplesAround(anchor time.Time, service, metricName string, preWindow, postWindow time.Duration) []MetricSample {
	w.mu.RLock()
	defer w.mu.RUnlock()

	earliest := anchor.Add(-preWindow)
	latest := anchor.Add(postWindow)
	var samples []MetricSample
	for _, e := range w.events {
		if e.Type != "metric" || e.Service != service {
			continue
		}
		if e.Timestamp.Before(earliest) || e.Timestamp.After(latest) {
			continue
		}
		bytes, _ := json.Marshal(e.Payload)
		var s MetricSample
		if err := json.Unmarshal(bytes, &s); err == nil && s.MetricName == metricName {
			samples = append(samples, s)
		}
	}
	return samples
}

func (w *Window) Close() error {
	close(w.stop)
	w.db.Close()
	return nil
}