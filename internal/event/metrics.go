package event

var CanonicalMetrics = []string{
	"error_rate",
	"http_request_duration_p99",
	"kafka_consumer_lag",
	"db_active_connections",
	"db_query_p99",
}

var canonicalSet = func() map[string]bool {
	m := make(map[string]bool, len(CanonicalMetrics))
	for _, n := range CanonicalMetrics {
		m[n] = true
	}
	return m
}()

func IsCanonicalMetric(name string) bool { return canonicalSet[name] }