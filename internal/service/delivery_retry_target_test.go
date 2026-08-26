package service_test

import (
	"testing"

	"clipboard/internal/model"
	"clipboard/internal/service"
	"clipboard/internal/store"
)

func TestDeliveryErrorControlsRetryAndCommit(t *testing.T) {
	t.Run("business rejection", func(t *testing.T) {
		adapter := store.NewDeliveryAdapter(&model.RejectedSyncError{Message: "device rejected content"})
		ledger := &store.DeliveryLedger{}
		err := service.NewDeliveryService(adapter, ledger, 3).Deliver()
		if !model.IsRejectedSyncError(err) {
			t.Fatalf("business rejection type must remain inspectable: %v", err)
		}
		if adapter.Calls() != 1 || ledger.Records() != 0 {
			t.Fatalf("business rejection must not retry or commit, calls=%d records=%d", adapter.Calls(), ledger.Records())
		}
	})

	t.Run("temporary failure then success", func(t *testing.T) {
		adapter := store.NewDeliveryAdapter(&model.TemporarySyncError{Message: "device busy"}, nil)
		ledger := &store.DeliveryLedger{}
		if err := service.NewDeliveryService(adapter, ledger, 3).Deliver(); err != nil {
			t.Fatalf("temporary failure should succeed on its retry: %v", err)
		}
		if adapter.Calls() != 2 || ledger.Records() != 1 {
			t.Fatalf("retry must leave one committed delivery, calls=%d records=%d", adapter.Calls(), ledger.Records())
		}
	})
}
