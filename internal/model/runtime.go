package model

import (
	"errors"
	"fmt"
	"strings"
	"sync"
)

// EntryDraft is the mutable representation used while applying entry policies.
type EntryDraft struct {
	Content  string
	Metadata map[string]string
}

func (d *EntryDraft) Normalize() {
	d.Content = strings.TrimSpace(d.Content)
	if d.Metadata == nil {
		d.Metadata = make(map[string]string)
	}
}

type ContentValidator interface {
	Validate(*EntryDraft) error
}

type KeywordValidator struct {
	Blocked []string
}

func (v *KeywordValidator) Validate(d *EntryDraft) error {
	for _, word := range v.Blocked {
		if strings.Contains(strings.ToLower(d.Content), strings.ToLower(word)) {
			return NewValidationError("content", "内容含有禁用词")
		}
	}
	return nil
}

type SnapshotInput struct {
	DeviceID string
	Entries  int
}

type SyncAttempt struct {
	JobID          string
	Version        int
	Status         string
	IdempotencyKey string
}

type RequestEnvelope struct {
	UserID  string
	Device  string
	Payload string
}

type EnvelopePool struct {
	mu   sync.Mutex
	free []*RequestEnvelope
}

func NewEnvelopePool() *EnvelopePool {
	return &EnvelopePool{}
}

func (p *EnvelopePool) Acquire(userID, device, payload string) *RequestEnvelope {
	p.mu.Lock()
	var env *RequestEnvelope
	if last := len(p.free) - 1; last >= 0 {
		env = p.free[last]
		p.free = p.free[:last]
	} else {
		env = &RequestEnvelope{}
	}
	p.mu.Unlock()
	env.UserID = userID
	env.Device = device
	env.Payload = payload
	return env
}

func (p *EnvelopePool) Release(env *RequestEnvelope) {
	p.mu.Lock()
	p.free = append(p.free, env)
	p.mu.Unlock()
}

type Preview struct {
	Title    string
	Body     string
	Complete bool
}

func (p *Preview) Render() string {
	if p == nil || !p.Complete {
		panic("preview is incomplete")
	}
	return p.Title + ": " + p.Body
}

type TemporarySyncError struct {
	Message string
}

func (e *TemporarySyncError) Error() string { return e.Message }

type RejectedSyncError struct {
	Message string
}

func (e *RejectedSyncError) Error() string { return e.Message }

func IsTemporarySyncError(err error) bool {
	var target *TemporarySyncError
	return errors.As(err, &target)
}

func IsRejectedSyncError(err error) bool {
	var target *RejectedSyncError
	return errors.As(err, &target)
}

func FormatSyncError(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("sync request failed: %w", err)
}
