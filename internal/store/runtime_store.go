package store

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"clipboard/internal/model"
)

var ErrResourceLimit = errors.New("export resource limit reached")
var ErrExportRejected = errors.New("export item rejected")

type ResourceTracker struct {
	mu        sync.Mutex
	maxOpen   int
	open      int
	committed int
	audits    []string
}

func NewResourceTracker(maxOpen int) *ResourceTracker {
	return &ResourceTracker{maxOpen: maxOpen}
}

type ExportUnit struct {
	tracker *ResourceTracker
	name    string
	fail    bool
	applied bool
	closed  bool
}

func (t *ResourceTracker) Open(name string, fail bool) (*ExportUnit, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.open >= t.maxOpen {
		return nil, ErrResourceLimit
	}
	t.open++
	return &ExportUnit{tracker: t, name: name, fail: fail}, nil
}

func (u *ExportUnit) Apply() error {
	if u.fail {
		return fmt.Errorf("%s: %w", u.name, ErrExportRejected)
	}
	u.applied = true
	return nil
}

func (u *ExportUnit) Commit() error {
	if !u.applied {
		return ErrExportRejected
	}
	u.tracker.mu.Lock()
	defer u.tracker.mu.Unlock()
	u.tracker.committed++
	return nil
}

func (u *ExportUnit) Close() {
	if u.closed {
		return
	}
	u.closed = true
	u.tracker.mu.Lock()
	u.tracker.open--
	u.tracker.mu.Unlock()
}

func (t *ResourceTracker) RecordAudit(name string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.audits = append(t.audits, name)
}

func (t *ResourceTracker) Stats() (open, committed int, audits []string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.open, t.committed, append([]string(nil), t.audits...)
}

type RemoteSyncClient struct {
	mu       sync.Mutex
	calls    int
	delay    time.Duration
	failures int
	reject   bool
}

func NewRemoteSyncClient(delay time.Duration, failures int) *RemoteSyncClient {
	return &RemoteSyncClient{delay: delay, failures: failures}
}

// WithRejection 配置该设备会明确拒绝剪贴内容（永久性失败），
// 用于驱动拒绝分支：拒绝不得重试或提交。
func (c *RemoteSyncClient) WithRejection(reject bool) *RemoteSyncClient {
	c.mu.Lock()
	c.reject = reject
	c.mu.Unlock()
	return c
}

func (c *RemoteSyncClient) Push(ctx context.Context, device string) error {
	c.mu.Lock()
	c.calls++
	call := c.calls
	reject := c.reject
	c.mu.Unlock()
	timer := time.NewTimer(c.delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
	}
	// 设备明确拒绝剪贴内容：返回可识别的拒绝错误，调用方据此终止而非重试。
	if reject {
		return &model.RejectedSyncError{Message: "device rejected clipboard content"}
	}
	if call <= c.failures {
		return &model.TemporarySyncError{Message: "remote device is busy"}
	}
	return nil
}

func (c *RemoteSyncClient) Calls() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.calls
}

func StreamSnapshots(ctx context.Context, inputs []model.SnapshotInput, out chan<- model.SnapshotInput) error {
	defer close(out)
	for _, input := range inputs {
		if input.DeviceID == "" {
			return model.NewValidationError("device_id", "设备ID不能为空")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case out <- input:
		}
	}
	return nil
}

type PolicyCatalog struct {
	blocked []string
}

func NewPolicyCatalog(blocked []string) *PolicyCatalog {
	return &PolicyCatalog{blocked: append([]string(nil), blocked...)}
}

func (c *PolicyCatalog) Validator() model.ContentValidator {
	if len(c.blocked) == 0 {
		return nil
	}
	return &model.KeywordValidator{Blocked: append([]string(nil), c.blocked...)}
}

type JobStore struct {
	mu          sync.Mutex
	jobs        map[string]model.SyncAttempt
	listCache   map[string]model.SyncAttempt
	sideEffects map[string]bool
	effectCount int
}

func NewJobStore() *JobStore {
	return &JobStore{
		jobs:        make(map[string]model.SyncAttempt),
		listCache:   make(map[string]model.SyncAttempt),
		sideEffects: make(map[string]bool),
	}
}

func (s *JobStore) Apply(attempt model.SyncAttempt, performEffect bool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.jobs[attempt.JobID]
	if ok && attempt.Version < current.Version {
		return false
	}
	if performEffect && !s.sideEffects[attempt.IdempotencyKey] {
		s.sideEffects[attempt.IdempotencyKey] = true
		s.effectCount++
	}
	s.jobs[attempt.JobID] = attempt
	s.listCache[attempt.JobID] = attempt
	return true
}

func (s *JobStore) Detail(id string) model.SyncAttempt {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.jobs[id]
}

func (s *JobStore) Listed(id string) model.SyncAttempt {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.listCache[id]
}

func (s *JobStore) EffectCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.effectCount
}

type IdentityAudit struct {
	UserID  string
	Device  string
	Payload string
}

type IdentityAuditStore struct {
	mu      sync.Mutex
	records []IdentityAudit
}

func (s *IdentityAuditStore) Append(record IdentityAudit) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records = append(s.records, record)
}

func (s *IdentityAuditStore) Records() []IdentityAudit {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]IdentityAudit(nil), s.records...)
}

type PreviewCache struct {
	mu    sync.Mutex
	items map[string]*model.Preview
}

func NewPreviewCache() *PreviewCache {
	return &PreviewCache{items: make(map[string]*model.Preview)}
}

func (c *PreviewCache) Put(key string, preview *model.Preview) error {
	if preview == nil || !preview.Complete {
		return errors.New("refusing incomplete preview")
	}
	copy := *preview
	c.mu.Lock()
	c.items[key] = &copy
	c.mu.Unlock()
	return nil
}

func (c *PreviewCache) Get(key string) (*model.Preview, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	preview, ok := c.items[key]
	if !ok {
		return nil, false
	}
	copy := *preview
	return &copy, true
}

type EntryIndex struct {
	mu      sync.RWMutex
	entries map[string][]string
}

func NewEntryIndex() *EntryIndex {
	return &EntryIndex{entries: make(map[string][]string)}
}

func (s *EntryIndex) Replace(id string, tags []string) {
	s.mu.Lock()
	s.entries[id] = append([]string(nil), tags...)
	s.mu.Unlock()
}

func (s *EntryIndex) Snapshot() map[string][]string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make(map[string][]string, len(s.entries))
	for id, tags := range s.entries {
		result[id] = append([]string(nil), tags...)
	}
	return result
}

type DeliveryAdapter struct {
	mu      sync.Mutex
	results []error
	calls   int
}

func NewDeliveryAdapter(results ...error) *DeliveryAdapter {
	return &DeliveryAdapter{results: append([]error(nil), results...)}
}

func (a *DeliveryAdapter) Send() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.calls++
	if len(a.results) == 0 {
		return nil
	}
	err := a.results[0]
	a.results = a.results[1:]
	if err == nil {
		return nil
	}
	// 用 %w 保留错误链，使调用方能够通过 errors.As/Is 识别拒绝与临时失败类型。
	return fmt.Errorf("sync request failed: %w", err)
}

func (a *DeliveryAdapter) Calls() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.calls
}

type DeliveryLedger struct {
	mu      sync.Mutex
	records int
}

func NewDeliveryLedger() *DeliveryLedger {
	return &DeliveryLedger{}
}

type DeliveryTx struct {
	ledger *DeliveryLedger
	staged bool
	done   bool
}

func (l *DeliveryLedger) Begin() *DeliveryTx { return &DeliveryTx{ledger: l} }
func (tx *DeliveryTx) Stage()                { tx.staged = true }

func (tx *DeliveryTx) Commit() error {
	if tx.done || !tx.staged {
		return errors.New("transaction is not committable")
	}
	tx.ledger.mu.Lock()
	tx.ledger.records++
	tx.ledger.mu.Unlock()
	tx.done = true
	return nil
}

func (tx *DeliveryTx) Rollback() error {
	if tx.done {
		return nil
	}
	tx.done = true
	return nil
}

func (l *DeliveryLedger) Records() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.records
}

type CommitPlan struct {
	mu       sync.Mutex
	failures []error
	commits  int
}

func NewCommitPlan(failures ...error) *CommitPlan {
	return &CommitPlan{failures: append([]error(nil), failures...)}
}

type FinalTx struct {
	plan *CommitPlan
}

func (p *CommitPlan) Begin() *FinalTx { return &FinalTx{plan: p} }

func (tx *FinalTx) Commit() error {
	tx.plan.mu.Lock()
	defer tx.plan.mu.Unlock()
	if len(tx.plan.failures) > 0 {
		err := tx.plan.failures[0]
		tx.plan.failures = tx.plan.failures[1:]
		if err != nil {
			return err
		}
	}
	tx.plan.commits++
	return nil
}

func (tx *FinalTx) Rollback() error { return nil }

func (p *CommitPlan) Commits() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.commits
}

type EventPublisher struct {
	mu     sync.Mutex
	events []string
}

func (p *EventPublisher) Publish(event string) {
	p.mu.Lock()
	p.events = append(p.events, event)
	p.mu.Unlock()
}

func (p *EventPublisher) Events() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.events...)
}

type AuditTrail struct {
	mu     sync.Mutex
	states []string
}

func (a *AuditTrail) Append(state string) {
	a.mu.Lock()
	a.states = append(a.states, state)
	a.mu.Unlock()
}

func (a *AuditTrail) States() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string(nil), a.states...)
}
