package service_test

import (
	"errors"
	"reflect"
	"testing"

	"clipboard/internal/service"
	"clipboard/internal/store"
)

func TestSuccessEventFollowsCommittedSync(t *testing.T) {
	plan := store.NewCommitPlan(errors.New("commit unavailable"), nil)
	publisher := &store.EventPublisher{}
	audit := &store.AuditTrail{}
	svc := service.NewFinalizeSyncService(plan, publisher, audit)
	if err := svc.Finalize("device-a"); err == nil {
		t.Fatal("failed commit must remain visible to the caller")
	}
	if plan.Commits() != 0 || len(publisher.Events()) != 0 || len(audit.States()) != 0 {
		t.Fatalf("failed commit published success state: commits=%d events=%v audit=%v", plan.Commits(), publisher.Events(), audit.States())
	}
	if err := svc.Finalize("device-a"); err != nil {
		t.Fatalf("second finalize should commit successfully: %v", err)
	}
	want := []string{"sync-succeeded:device-a"}
	if plan.Commits() != 1 || !reflect.DeepEqual(publisher.Events(), want) || !reflect.DeepEqual(audit.States(), want) {
		t.Fatalf("successful retry must publish exactly one terminal event: commits=%d events=%v audit=%v", plan.Commits(), publisher.Events(), audit.States())
	}
}
