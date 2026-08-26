package service

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"clipboard/internal/model"
	"clipboard/internal/store"
)

type ExportBatchService struct {
	tracker *store.ResourceTracker
}

func NewExportBatchService(tracker *store.ResourceTracker) *ExportBatchService {
	return &ExportBatchService{tracker: tracker}
}

func (s *ExportBatchService) Process(names []string, failures map[string]bool) error {
	for _, name := range names {
		if err := s.processOne(name, failures[name]); err != nil {
			return err
		}
	}
	return nil
}

func (s *ExportBatchService) processOne(name string, fail bool) error {
	unit, err := s.tracker.Open(name, fail)
	if err != nil {
		return err
	}
	defer unit.Close()
	if err := unit.Apply(); err != nil {
		return err
	}
	if err := unit.Commit(); err != nil {
		return err
	}
	s.tracker.RecordAudit(name)
	return nil
}

type RetrySyncService struct {
	client      *store.RemoteSyncClient
	maxAttempts int
}

func NewRetrySyncService(client *store.RemoteSyncClient, maxAttempts int) *RetrySyncService {
	return &RetrySyncService{client: client, maxAttempts: maxAttempts}
}

func (s *RetrySyncService) Push(ctx context.Context, device string) error {
	var last error
	for attempt := 0; attempt < s.maxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		last = s.client.Push(ctx, device)
		if last == nil {
			return nil
		}
		// 设备明确拒绝剪贴内容：永久性失败，立即返回，不重试也不产生已提交记录。
		if model.IsRejectedSyncError(last) {
			return last
		}
		// 非临时错误不可重试，保留原始错误类型返回。
		if !model.IsTemporarySyncError(last) {
			return last
		}
	}
	return last
}

func CollectSnapshots(ctx context.Context, inputs []model.SnapshotInput) ([]model.SnapshotInput, error) {
	out := make(chan model.SnapshotInput)
	errCh := make(chan error, 1)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		errCh <- store.StreamSnapshots(ctx, inputs, out)
	}()
	go func() {
		wg.Wait()
		close(errCh)
	}()
	result := make([]model.SnapshotInput, 0, len(inputs))
	for item := range out {
		result = append(result, item)
	}
	err := <-errCh
	return result, err
}

type EntryPolicyService struct {
	catalog *store.PolicyCatalog
}

func NewEntryPolicyService(catalog *store.PolicyCatalog) *EntryPolicyService {
	return &EntryPolicyService{catalog: catalog}
}

func (s *EntryPolicyService) Accept(draft *model.EntryDraft) error {
	draft.Normalize()
	validator := s.catalog.Validator()
	if validator != nil {
		if err := validator.Validate(draft); err != nil {
			return err
		}
	}
	draft.Metadata["policy"] = "accepted"
	return nil
}

type VersionedSyncService struct {
	store *store.JobStore
}

func NewVersionedSyncService(st *store.JobStore) *VersionedSyncService {
	return &VersionedSyncService{store: st}
}

func (s *VersionedSyncService) Attempt(jobID string, version int) model.SyncAttempt {
	return model.SyncAttempt{
		JobID:          jobID,
		Version:        version,
		Status:         "running",
		IdempotencyKey: "sync:" + jobID,
	}
}

func (s *VersionedSyncService) Complete(attempt model.SyncAttempt, status string) bool {
	attempt.Status = status
	return s.store.Apply(attempt, status == "succeeded")
}

type AsyncIdentityService struct {
	audits *store.IdentityAuditStore
}

func NewAsyncIdentityService(audits *store.IdentityAuditStore) *AsyncIdentityService {
	return &AsyncIdentityService{audits: audits}
}

func (s *AsyncIdentityService) RecordAfter(env *model.RequestEnvelope, ready <-chan struct{}, done chan<- struct{}) {
	snapshot := store.IdentityAudit{UserID: env.UserID, Device: env.Device, Payload: env.Payload}
	go func() {
		defer close(done)
		<-ready
		s.audits.Append(snapshot)
	}()
}

type PreviewService struct {
	cache *store.PreviewCache
}

func NewPreviewService(cache *store.PreviewCache) *PreviewService {
	return &PreviewService{cache: cache}
}

func (s *PreviewService) Build(key, title, body string, panicAfterTitle bool) (preview *model.Preview, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			preview = nil
			err = fmt.Errorf("preview build failed: %v", recovered)
		}
	}()
	local := &model.Preview{Title: title}
	if panicAfterTitle {
		panic("body decoder failed")
	}
	local.Body = body
	local.Complete = true
	if err := s.cache.Put(key, local); err != nil {
		return nil, err
	}
	return local, nil
}

func (s *PreviewService) Get(key string) (*model.Preview, bool) {
	return s.cache.Get(key)
}

type TagCountService struct {
	index *store.EntryIndex
}

func NewTagCountService(index *store.EntryIndex) *TagCountService {
	return &TagCountService{index: index}
}

func (s *TagCountService) CountAfter(started chan<- struct{}, release <-chan struct{}) map[string]int {
	snapshot := s.index.Snapshot()
	close(started)
	<-release
	counts := make(map[string]int)
	for _, tags := range snapshot {
		for _, tag := range tags {
			counts[tag]++
		}
	}
	return counts
}

type DeliveryService struct {
	adapter     *store.DeliveryAdapter
	ledger      *store.DeliveryLedger
	maxAttempts int
}

func NewDeliveryService(adapter *store.DeliveryAdapter, ledger *store.DeliveryLedger, maxAttempts int) *DeliveryService {
	return &DeliveryService{adapter: adapter, ledger: ledger, maxAttempts: maxAttempts}
}

func (s *DeliveryService) Deliver() error {
	var last error
	for attempt := 0; attempt < s.maxAttempts; attempt++ {
		tx := s.ledger.Begin()
		tx.Stage()
		last = s.adapter.Send()
		if last != nil {
			// 失败尝试不得落账：回滚而非提交，避免一次成功推送留下多条已提交记录。
			_ = tx.Rollback()
			// 设备明确拒绝剪贴内容属于永久性失败：立即终止，既不重试也不提交。
			if model.IsRejectedSyncError(last) {
				return last
			}
			// 非临时错误同样不可重试，直接返回并保留可识别的错误类型。
			if !model.IsTemporarySyncError(last) {
				return last
			}
			continue
		}
		// 成功只提交一次：临时失败在此前已全部回滚。
		if err := tx.Commit(); err != nil {
			return err
		}
		return nil
	}
	return last
}

type FinalizeSyncService struct {
	plan      *store.CommitPlan
	publisher *store.EventPublisher
	audit     *store.AuditTrail
}

func NewFinalizeSyncService(plan *store.CommitPlan, publisher *store.EventPublisher, audit *store.AuditTrail) *FinalizeSyncService {
	return &FinalizeSyncService{plan: plan, publisher: publisher, audit: audit}
}

func (s *FinalizeSyncService) Finalize(device string) error {
	tx := s.plan.Begin()
	if err := tx.Commit(); err != nil {
		rollbackErr := tx.Rollback()
		if rollbackErr != nil {
			return errors.Join(err, rollbackErr)
		}
		return err
	}
	event := "sync-succeeded:" + device
	s.publisher.Publish(event)
	s.audit.Append(event)
	return nil
}
