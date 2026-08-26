package service

import (
	"fmt"
	"sort"
	"time"
	"clipboard/internal/model"
	"clipboard/pkg/idgen"
)

// CreateTag 校验并创建标签。
func (s *Service) CreateTag(input model.Tag) (*model.Tag, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateTag(&input); err != nil {
		return nil, err
	}
	s.log.Infof("create tag id=%s", input.ID)
	return &input, nil
}

// GetTag 按 ID 查询标签。
func (s *Service) GetTag(id string) (*model.Tag, error) {
	return s.store.GetTag(id)
}

// ListTags 按筛选条件分页查询标签。
func (s *Service) ListTags(filter model.TagFilter, page, size int) ([]*model.Tag, int, error) {
	all := s.store.ListTags()
	matched := make([]*model.Tag, 0, len(all))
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
		return []*model.Tag{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateTag 更新标签可编辑字段。
func (s *Service) UpdateTag(id string, input model.Tag) (*model.Tag, error) {
	existing, err := s.store.GetTag(id)
	if err != nil {
		return nil, err
	}
	existing.Name = input.Name
	existing.Color = input.Color
	existing.UsageCount = input.UsageCount
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateTag(existing); err != nil {
		return nil, err
	}
	s.log.Infof("update tag id=%s", id)
	return existing, nil
}

// DeleteTag 删除标签。
func (s *Service) DeleteTag(id string) error {
	if err := s.store.DeleteTag(id); err != nil {
		return err
	}
	s.log.Infof("delete tag id=%s", id)
	return nil
}

// TransitionTag 执行状态流转。
func (s *Service) TransitionTag(id, target string) (*model.Tag, error) {
	x, err := s.store.GetTag(id)
	if err != nil {
		return nil, err
	}
	if target == "" {
		return nil, model.NewValidationError("status", "目标状态不能为空")
	}
	if !model.CanTagTransition(x.Status, target) {
		return nil, model.NewValidationError("status", fmt.Sprintf("不允许从 %s 流转到 %s", x.Status, target))
	}
	x.Status = target
	x.UpdatedAt = time.Now()
	if err := s.store.UpdateTag(x); err != nil {
		return nil, err
	}
	s.log.Infof("transition tag id=%s to=%s", id, target)
	return x, nil
}