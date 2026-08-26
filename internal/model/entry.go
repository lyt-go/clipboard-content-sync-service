package model

import (
	"strings"
	"time"
)

const EntryKindText = "text"
const EntryKindLink = "link"
const EntryKindCode = "code"

const EntryStatusActive = "active"
const EntryStatusArchived = "archived"
const EntryStatusPinned = "pinned"

// Entry 剪贴条目。
type Entry struct {
	ID string `json:"id"`
	Title string `json:"title"`
	Content string `json:"content"`
	GroupID string `json:"group_id"`
	Tag string `json:"tag"`
	Size int `json:"size"`
	Kind string `json:"kind"`
	Status string `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *Entry) Validate() error {
	x.Title = strings.TrimSpace(x.Title)
	if x.Title == "" {
		return NewValidationError("title", "标题不能为空")
	}
	x.Content = strings.TrimSpace(x.Content)
	if x.Content == "" {
		return NewValidationError("content", "内容不能为空")
	}
	if x.Kind == "" {
		x.Kind = EntryKindText
	}
	if x.Kind != EntryKindText && x.Kind != EntryKindLink && x.Kind != EntryKindCode {
		return NewValidationError("Kind", "条目类型不合法")
	}
	if x.Status == "" {
		x.Status = EntryStatusActive
	}
	if x.Status != EntryStatusActive && x.Status != EntryStatusArchived && x.Status != EntryStatusPinned {
		return NewValidationError("status", "状态不合法")
	}
	if x.Size < 0 {
		return NewValidationError("size", "大小(字节)不能为负数")
	}
	return nil
}

// EntryFilter 列表筛选条件。
type EntryFilter struct {
	GroupID string
	Tag string
	Kind string
	Status string
	Keyword string
}

func (f EntryFilter) Match(x *Entry) bool {
	if f.GroupID != "" && x.GroupID != f.GroupID {
		return false
	}
	if f.Tag != "" && x.Tag != f.Tag {
		return false
	}
	if f.Kind != "" && x.Kind != f.Kind {
		return false
	}
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if !strings.Contains(strings.ToLower(x.Title), k) && !strings.Contains(strings.ToLower(x.Content), k) {
			return false
		}
	}
	return true
}

var entryTransitions = map[string]map[string]bool{
	EntryStatusActive: {EntryStatusArchived: true, EntryStatusPinned: true},
	EntryStatusArchived: {EntryStatusActive: true},
	EntryStatusPinned: {EntryStatusActive: true},
}

func CanEntryTransition(from, to string) bool {
	if m, ok := entryTransitions[from]; ok {
		return m[to]
	}
	return false
}