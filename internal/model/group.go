package model

import (
	"strings"
	"time"
)

const GroupStatusActive = "active"
const GroupStatusArchived = "archived"

// Group 分组。
type Group struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Color string `json:"color"`
	SortOrder int `json:"sort_order"`
	Status string `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *Group) Validate() error {
	x.Name = strings.TrimSpace(x.Name)
	if x.Name == "" {
		return NewValidationError("name", "名称不能为空")
	}
	if x.Status == "" {
		x.Status = GroupStatusActive
	}
	if x.Status != GroupStatusActive && x.Status != GroupStatusArchived {
		return NewValidationError("status", "状态不合法")
	}
	if x.SortOrder < 0 {
		return NewValidationError("sort_order", "排序值不能为负数")
	}
	return nil
}

// GroupFilter 列表筛选条件。
type GroupFilter struct {
	Status string
	Keyword string
}

func (f GroupFilter) Match(x *Group) bool {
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

var groupTransitions = map[string]map[string]bool{
	GroupStatusActive: {GroupStatusArchived: true},
	GroupStatusArchived: {GroupStatusActive: true},
}

func CanGroupTransition(from, to string) bool {
	if m, ok := groupTransitions[from]; ok {
		return m[to]
	}
	return false
}