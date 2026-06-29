package correlation

import (
	"math"
	"sync"
	"time"
)


const (
	ewmaAlpha            = 0.1
	minSamplesForBaseline = 30
	defaultSigmaThreshold = 5.0
)

type BaselineKey struct {
	ProjectID string
	Service string
	Metric  string
}

type Baseline struct {
	Mean           float64
	StdDev         float64
	Samples        int
	LastUpdate     time.Time
	InAnomalyState bool      
	AnomalyFiredAt time.Time 
}

type Detector struct {
	mu        sync.RWMutex
	baselines map[BaselineKey]*Baseline
	threshold float64
}

type BaselineSnapshot struct {
	ProjectID string
	Service   string
	Metric    string
	Samples   int
	Required  int
	Mean      float64
	StdDev    float64
	Ready     bool
}

func NewDetector() *Detector {
	return &Detector{
		baselines: make(map[BaselineKey]*Baseline),
		threshold: defaultSigmaThreshold,
	}
}

type Anomaly struct {
	Key            BaselineKey
	ObservedValue  float64
	Baseline       float64
	DeviationSigma float64
	Timestamp      time.Time
}


func (d *Detector) Observe(key BaselineKey, value float64, ts time.Time) *Anomaly {
	d.mu.Lock()
	defer d.mu.Unlock()

	b, exists := d.baselines[key]
	if !exists {
		b = &Baseline{
			Mean:       value,
			StdDev:     0,
			Samples:    1,
			LastUpdate: ts,
		}
		d.baselines[key] = b
		return nil
	}

	var detected *Anomaly
	if b.Samples >= minSamplesForBaseline && b.StdDev >= 0.01 {
		deviation := math.Abs(value-b.Mean) / b.StdDev
		if deviation >= d.threshold {
			if !b.InAnomalyState || ts.Sub(b.AnomalyFiredAt) > 60*time.Second {
				detected = &Anomaly{
					Key:            key,
					ObservedValue:  value,
					Baseline:       b.Mean,
					DeviationSigma: deviation,
					Timestamp:      ts,
				}
				b.InAnomalyState = true
				b.AnomalyFiredAt = ts
			}
		} else if b.InAnomalyState && ts.Sub(b.AnomalyFiredAt) > 120*time.Second {

			b.InAnomalyState = false
		}
	}

	if detected == nil && !b.InAnomalyState {
		prevMean := b.Mean
		b.Mean = ewmaAlpha*value + (1-ewmaAlpha)*b.Mean
		variance := (1-ewmaAlpha)*(b.StdDev*b.StdDev) + ewmaAlpha*math.Pow(value-prevMean, 2)
		b.StdDev = math.Sqrt(variance)
		b.Samples++
		b.LastUpdate = ts
	}

	return detected
}

func (d *Detector) Snapshot() []BaselineSnapshot {
	d.mu.RLock()
	defer d.mu.RUnlock()
	out := make([]BaselineSnapshot, 0, len(d.baselines))
	for k, b := range d.baselines {
		out = append(out, BaselineSnapshot{
			ProjectID: k.ProjectID,
			Service:   k.Service,
			Metric:    k.Metric,
			Samples:   b.Samples,
			Required:  minSamplesForBaseline,
			Mean:      b.Mean,
			StdDev:    b.StdDev,
			Ready:     b.Samples >= minSamplesForBaseline,
		})
	}
	return out
}

func (d *Detector) GetBaseline(key BaselineKey) (Baseline, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	b, ok := d.baselines[key]
	if !ok {
		return Baseline{}, false
	}
	return *b, true
}