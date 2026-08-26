package service_test

import (
	"testing"
	"time"

	"clipboard/internal/service"
	"clipboard/internal/store"
)

func TestTagAggregationUsesRequestSnapshot(t *testing.T) {
	index := store.NewEntryIndex()
	index.Replace("entry-1", []string{"alpha"})
	svc := service.NewTagCountService(index)
	started := make(chan struct{})
	release := make(chan struct{})
	done := make(chan map[string]int, 1)
	go func() { done <- svc.CountAfter(started, release) }()
	<-started
	index.Replace("entry-1", []string{"beta"})
	close(release)
	select {
	case counts := <-done:
		if counts["alpha"] != 1 || counts["beta"] != 0 {
			t.Fatalf("in-flight tag aggregation changed after a later update: %v", counts)
		}
	case <-time.After(time.Second):
		t.Fatal("tag aggregation did not complete")
	}

	index.Replace("entry-1", []string{"gamma"})
	started2, release2 := make(chan struct{}), make(chan struct{})
	done2 := make(chan map[string]int, 1)
	go func() { done2 <- svc.CountAfter(started2, release2) }()
	<-started2
	close(release2)
	counts := <-done2
	if counts["gamma"] != 1 || counts["alpha"] != 0 {
		t.Fatalf("new aggregation reused an earlier request snapshot: %v", counts)
	}
}
