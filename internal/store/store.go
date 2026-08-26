// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"clipboard/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	CreateEntry(x *model.Entry) error
	GetEntry(id string) (*model.Entry, error)
	ListEntries() []*model.Entry
	UpdateEntry(x *model.Entry) error
	DeleteEntry(id string) error
	CreateGroup(x *model.Group) error
	GetGroup(id string) (*model.Group, error)
	ListGroups() []*model.Group
	UpdateGroup(x *model.Group) error
	DeleteGroup(id string) error
	CreateTag(x *model.Tag) error
	GetTag(id string) (*model.Tag, error)
	ListTags() []*model.Tag
	UpdateTag(x *model.Tag) error
	DeleteTag(id string) error
	CreateSyncLog(x *model.SyncLog) error
	GetSyncLog(id string) (*model.SyncLog, error)
	ListSyncLogs() []*model.SyncLog
	UpdateSyncLog(x *model.SyncLog) error
	DeleteSyncLog(id string) error
	CreateExpiryRule(x *model.ExpiryRule) error
	GetExpiryRule(id string) (*model.ExpiryRule, error)
	ListExpiryRules() []*model.ExpiryRule
	UpdateExpiryRule(x *model.ExpiryRule) error
	DeleteExpiryRule(id string) error
	CreateDevice(x *model.Device) error
	GetDevice(id string) (*model.Device, error)
	ListDevices() []*model.Device
	UpdateDevice(x *model.Device) error
	DeleteDevice(id string) error
}