package service

import (
	"fmt"
	"sort"
	"time"
	"clipboard/internal/model"
	"clipboard/pkg/idgen"
)

// CreateExpiryRule 校验并创建过期策略。
func (s *Service) CreateExpiryRule(input model.ExpiryRule) (*model.ExpiryRule, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateExpiryRule(&input); err != nil {
		return nil, err
	}
	s.log.Infof("create expiryRule id=%s", input.ID)
	return &input, nil
}

// GetExpiryRule 按 ID 查询过期策略。
func (s *Service) GetExpiryRule(id string) (*model.ExpiryRule, error) {
	return s.store.GetExpiryRule(id)
}

// ListExpiryRules 按筛选条件分页查询过期策略。
func (s *Service) ListExpiryRules(filter model.ExpiryRuleFilter, page, size int) ([]*model.ExpiryRule, int, error) {
	all := s.store.ListExpiryRules()
	matched := make([]*model.ExpiryRule, 0, len(all))
	for _, x := range all {
		if filter.Match(x) {
			matched = append(matched, x)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.ExpiryRule{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateExpiryRule 更新过期策略可编辑字段。
func (s *Service) UpdateExpiryRule(id string, input model.ExpiryRule) (*model.ExpiryRule, error) {
	existing, err := s.store.GetExpiryRule(id)
	if err != nil {
		return nil, err
	}
	existing.Name = input.Name
	existing.Days = input.Days
	existing.MaxSize = input.MaxSize
	existing.Kind = input.Kind
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateExpiryRule(existing); err != nil {
		return nil, err
	}
	s.log.Infof("update expiryRule id=%s", id)
	return existing, nil
}

// DeleteExpiryRule 删除过期策略。
func (s *Service) DeleteExpiryRule(id string) error {
	if err := s.store.DeleteExpiryRule(id); err != nil {
		return err
	}
	s.log.Infof("delete expiryRule id=%s", id)
	return nil
}

// TransitionExpiryRule 执行状态流转。
func (s *Service) TransitionExpiryRule(id, target string) (*model.ExpiryRule, error) {
	x, err := s.store.GetExpiryRule(id)
	if err != nil {
		return nil, err
	}
	if target == "" {
		return nil, model.NewValidationError("status", "目标状态不能为空")
	}
	if !model.CanExpiryRuleTransition(x.Status, target) {
		return nil, model.NewValidationError("status", fmt.Sprintf("不允许从 %s 流转到 %s", x.Status, target))
	}
	x.Status = target
	x.UpdatedAt = time.Now()
	if err := s.store.UpdateExpiryRule(x); err != nil {
		return nil, err
	}
	s.log.Infof("transition expiryRule id=%s to=%s", id, target)
	return x, nil
}