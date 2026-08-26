package service

import (
	"fmt"
	"sort"
	"time"
	"clipboard/internal/model"
	"clipboard/pkg/idgen"
)

// CreateGroup 校验并创建分组。
func (s *Service) CreateGroup(input model.Group) (*model.Group, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateGroup(&input); err != nil {
		return nil, err
	}
	s.log.Infof("create group id=%s", input.ID)
	return &input, nil
}

// GetGroup 按 ID 查询分组。
func (s *Service) GetGroup(id string) (*model.Group, error) {
	return s.store.GetGroup(id)
}

// ListGroups 按筛选条件分页查询分组。
func (s *Service) ListGroups(filter model.GroupFilter, page, size int) ([]*model.Group, int, error) {
	all := s.store.ListGroups()
	matched := make([]*model.Group, 0, len(all))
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
		return []*model.Group{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateGroup 更新分组可编辑字段。
func (s *Service) UpdateGroup(id string, input model.Group) (*model.Group, error) {
	existing, err := s.store.GetGroup(id)
	if err != nil {
		return nil, err
	}
	existing.Name = input.Name
	existing.Color = input.Color
	existing.SortOrder = input.SortOrder
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateGroup(existing); err != nil {
		return nil, err
	}
	s.log.Infof("update group id=%s", id)
	return existing, nil
}

// DeleteGroup 删除分组。
func (s *Service) DeleteGroup(id string) error {
	if err := s.store.DeleteGroup(id); err != nil {
		return err
	}
	s.log.Infof("delete group id=%s", id)
	return nil
}

// TransitionGroup 执行状态流转。
func (s *Service) TransitionGroup(id, target string) (*model.Group, error) {
	x, err := s.store.GetGroup(id)
	if err != nil {
		return nil, err
	}
	if target == "" {
		return nil, model.NewValidationError("status", "目标状态不能为空")
	}
	if !model.CanGroupTransition(x.Status, target) {
		return nil, model.NewValidationError("status", fmt.Sprintf("不允许从 %s 流转到 %s", x.Status, target))
	}
	x.Status = target
	x.UpdatedAt = time.Now()
	if err := s.store.UpdateGroup(x); err != nil {
		return nil, err
	}
	s.log.Infof("transition group id=%s to=%s", id, target)
	return x, nil
}