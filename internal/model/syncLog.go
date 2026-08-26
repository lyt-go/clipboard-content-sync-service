package model

import (
	"strings"
	"time"
)

const SyncLogActionPush = "push"
const SyncLogActionPull = "pull"

const SyncLogSyncStatusSuccess = "success"
const SyncLogSyncStatusFailed = "failed"

// SyncLog 同步记录。
type SyncLog struct {
	ID string `json:"id"`
	DeviceID string `json:"device_id"`
	EntryCount int `json:"entry_count"`
	ErrorMsg string `json:"error_msg"`
	Action string `json:"action"`
	SyncStatus string `json:"sync_status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *SyncLog) Validate() error {
	x.DeviceID = strings.TrimSpace(x.DeviceID)
	if x.DeviceID == "" {
		return NewValidationError("device_id", "设备ID不能为空")
	}
	if x.Action == "" {
		x.Action = SyncLogActionPull
	}
	if x.Action != SyncLogActionPush && x.Action != SyncLogActionPull {
		return NewValidationError("Action", "同步动作不合法")
	}
	if x.SyncStatus == "" {
		x.SyncStatus = SyncLogSyncStatusSuccess
	}
	if x.SyncStatus != SyncLogSyncStatusSuccess && x.SyncStatus != SyncLogSyncStatusFailed {
		return NewValidationError("SyncStatus", "同步状态不合法")
	}
	if x.EntryCount < 0 {
		return NewValidationError("entry_count", "条目数不能为负数")
	}
	return nil
}

// SyncLogFilter 列表筛选条件。
type SyncLogFilter struct {
	DeviceID string
	Action string
	SyncStatus string
}

func (f SyncLogFilter) Match(x *SyncLog) bool {
	if f.DeviceID != "" && x.DeviceID != f.DeviceID {
		return false
	}
	if f.Action != "" && x.Action != f.Action {
		return false
	}
	if f.SyncStatus != "" && x.SyncStatus != f.SyncStatus {
		return false
	}
	return true
}
