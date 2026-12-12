package client

import (
	"context"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/Chalupa-Tech/go-telemetry-mesh/internal/metrics"
)

// stallingResolver answers only when its context ends, like a DNS server
// that never replies.
type stallingResolver struct{ sawDeadline chan bool }

func (r stallingResolver) LookupHost(ctx context.Context, _ string) ([]string, error) {
	_, ok := ctx.Deadline()
	r.sawDeadline <- ok
	<-ctx.Done()
	return nil, ctx.Err()
}

// A lookup that never answers ends by the next tick, so the loop goes on.
func TestScanAndPing_LookupEndsAtTimeout(t *testing.T) {
	r := stallingResolver{sawDeadline: make(chan bool, 1)}
	reg := prometheus.NewRegistry()
	m := metrics.NewCollector(reg)
	c := NewMeshClient("mesh-headless", "9000", "node-a", "10.0.0.1", 50*time.Millisecond, time.Hour, m)
	c.resolver = r
	m.PeersDiscovered.Set(3) // the last good scan
	m.ClusterHealthy.Set(1)

	done := make(chan struct{})
	go func() {
		c.scanAndPing(context.Background())
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("scanAndPing still waiting on a lookup that never answers")
	}
	if !<-r.sawDeadline {
		t.Error("the lookup got a context without a deadline")
	}
	// No peer was checked, so the gauges do not keep the last good scan.
	families, err := reg.Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range families {
		switch f.GetName() {
		case "telemetry_mesh_cluster_healthy", "telemetry_mesh_peers_discovered":
			if v := f.GetMetric()[0].GetGauge().GetValue(); v != 0 {
				t.Errorf("%s = %v after a failed lookup, want 0", f.GetName(), v)
			}
		}
	}
}

// Shutdown ends a lookup in progress.
func TestScanAndPing_LookupEndsWithContext(t *testing.T) {
	r := stallingResolver{sawDeadline: make(chan bool, 1)}
	c := NewMeshClient("mesh-headless", "9000", "node-a", "10.0.0.1", time.Minute, time.Hour, nil)
	c.resolver = r

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		c.scanAndPing(ctx)
		close(done)
	}()
	<-r.sawDeadline
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("scanAndPing did not return after its context was cancelled")
	}
}
