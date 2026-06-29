package main

import (
	"bytes"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"google.golang.org/protobuf/proto"

	colmetricspb "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	metricspb "go.opentelemetry.io/proto/otlp/metrics/v1"
	resourcepb "go.opentelemetry.io/proto/otlp/resource/v1"
)

func main() {
	endpoint := flag.String("endpoint", "http://localhost:8080/v1/metrics", "OTLP metrics endpoint (default-project path)")
	service := flag.String("service", "checkout-svc", "service.name resource attribute")
	metricName := flag.String("metric", "http.server.request.duration", "OTel metric name (tests nameMap translation)")
	useJSON := flag.Bool("json", false, "send application/json instead of x-protobuf")
	flag.Parse()

	start := time.Now().Add(-25 * time.Minute)
	log.Printf("sending 40 baseline points for service=%q metric=%q -> %s", *service, *metricName, *endpoint)
	for i := 0; i < 40; i++ {
		ts := start.Add(time.Duration(i) * 30 * time.Second)
		val := 4.0 + rand.NormFloat64()*0.4
		if err := send(*endpoint, *service, *metricName, val, ts, *useJSON); err != nil {
			log.Fatalf("baseline send %d failed: %v", i, err)
		}
	}

	spikeStart := start.Add(21 * time.Minute)
	log.Printf("sending spike...")
	for i := 0; i < 6; i++ {
		ts := spikeStart.Add(time.Duration(i*5) * time.Second)
		val := 38.0 + rand.NormFloat64()*1.5
		if err := send(*endpoint, *service, *metricName, val, ts, *useJSON); err != nil {
			log.Fatalf("spike send %d failed: %v", i, err)
		}
	}

	log.Printf("done. watch argus logs for: [ANOMALY] service=%s  then  diagnosed: mode=novel (no deploy/log evidence)", *service)
}

func send(endpoint, service, metricName string, value float64, ts time.Time, useJSON bool) error {
	req := &colmetricspb.ExportMetricsServiceRequest{
		ResourceMetrics: []*metricspb.ResourceMetrics{{
			Resource: &resourcepb.Resource{
				Attributes: []*commonpb.KeyValue{{
					Key:   "service.name",
					Value: &commonpb.AnyValue{Value: &commonpb.AnyValue_StringValue{StringValue: service}},
				}},
			},
			ScopeMetrics: []*metricspb.ScopeMetrics{{
				Metrics: []*metricspb.Metric{{
					Name: metricName,
					Data: &metricspb.Metric_Gauge{Gauge: &metricspb.Gauge{
						DataPoints: []*metricspb.NumberDataPoint{{
							TimeUnixNano: uint64(ts.UnixNano()),
							Value:        &metricspb.NumberDataPoint_AsDouble{AsDouble: value},
						}},
					}},
				}},
			}},
		}},
	}

	var body []byte
	var contentType string
	var err error
	if useJSON {
		return fmt.Errorf("json mode: use protojson.Marshal if you want it; binary is default")
	}
	body, err = proto.Marshal(req)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	contentType = "application/x-protobuf"

	httpReq, err := http.NewRequest("POST", endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", contentType)

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}