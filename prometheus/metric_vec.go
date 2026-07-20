package prometheus

import (
	"sync"
)

// metricMap is a helper for MetricVec to manage the metrics.
type metricMap struct {
	mu      sync.RWMutex
	metrics map[string]Metric
}

func (m *metricMap) collect(ch chan<- Metric) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, metric := range m.metrics {
		ch <- metric
	}
}

func (m *metricMap) delete(labels map[string]string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	// Implementation of label hashing and deletion...
	return true
}