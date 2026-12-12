package client

import (
	"context"
	"testing"
	"time"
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

// A lookup that never answers ends at the ping timeout, so the loop goes on.
func TestScanAndPing_LookupEndsAtTimeout(t *testing.T) {
	r := stallingResolver{sawDeadline: make(chan bool, 1)}
	c := NewMeshClient("mesh-headless", "9000", "node-a", "10.0.0.1", time.Minute, 50*time.Millisecond, nil)
	c.resolver = r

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
