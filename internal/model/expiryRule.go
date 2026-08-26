package model

import (
	"strings"
	"time"
)

const ExpiryRuleKindDays = "days"
const ExpiryRuleKindSize = "size"
const ExpiryRuleKindNever = "never"

const ExpiryRuleStatusEnabled = "enabled"
const ExpiryRuleStatusDisabled = "disabled"

// ExpiryRule 过期策略。
type ExpiryRule struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Days int `json:"days"`
	MaxSize int `json:"max_size"`
	Kind string `json:"kind"`
	Status string `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *ExpiryRule) Validate() error {
	x.Name = strings.TrimSpace(x.Name)
	if x.Name == "" {
		return NewValidationError("name", "名称不能为空")
	}
	if x.Kind == "" {
		x.Kind = ExpiryRuleKindNever
	}
	if x.Kind != ExpiryRuleKindDays && x.Kind != ExpiryRuleKindSize && x.Kind != ExpiryRuleKindNever {
		return NewValidationError("Kind", "过期方式不合法")
	}
	if x.Status == "" {
		x.Status = ExpiryRuleStatusEnabled
	}
	if x.Status != ExpiryRuleStatusEnabled && x.Status != ExpiryRuleStatusDisabled {
		return NewValidationError("status", "状态不合法")
	}
	if x.Days < 0 {
		return NewValidationError("days", "保留天数不能为负数")
	}
	if x.MaxSize < 0 {
		return NewValidationError("max_size", "大小上限(字节)不能为负数")
	}
	return nil
}

// ExpiryRuleFilter 列表筛选条件。
type ExpiryRuleFilter struct {
	Kind string
	Status string
}

func (f ExpiryRuleFilter) Match(x *ExpiryRule) bool {
	if f.Kind != "" && x.Kind != f.Kind {
		return false
	}
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	return true
}

var expiryRuleTransitions = map[string]map[string]bool{
	ExpiryRuleStatusEnabled: {ExpiryRuleStatusDisabled: true},
	ExpiryRuleStatusDisabled: {ExpiryRuleStatusEnabled: true},
}

func CanExpiryRuleTransition(from, to string) bool {
	if m, ok := expiryRuleTransitions[from]; ok {
		return m[to]
	}
	return false
}