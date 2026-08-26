package model

import (
	"strings"
	"time"
)

const TagStatusActive = "active"
const TagStatusArchived = "archived"

// Tag 标签。
type Tag struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Color string `json:"color"`
	UsageCount int `json:"usage_count"`
	Status string `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *Tag) Validate() error {
	x.Name = strings.TrimSpace(x.Name)
	if x.Name == "" {
		return NewValidationError("name", "名称不能为空")
	}
	if x.Status == "" {
		x.Status = TagStatusActive
	}
	if x.Status != TagStatusActive && x.Status != TagStatusArchived {
		return NewValidationError("status", "状态不合法")
	}
	if x.UsageCount < 0 {
		return NewValidationError("usage_count", "使用次数不能为负数")
	}
	return nil
}

// TagFilter 列表筛选条件。
type TagFilter struct {
	Status string
	Keyword string
}

func (f TagFilter) Match(x *Tag) bool {
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if !strings.Contains(strings.ToLower(x.Name), k) {
			return false
		}
	}
	return true
}

var tagTransitions = map[string]map[string]bool{
	TagStatusActive: {TagStatusArchived: true},
	TagStatusArchived: {TagStatusActive: true},
}

func CanTagTransition(from, to string) bool {
	if m, ok := tagTransitions[from]; ok {
		return m[to]
	}
	return false
}