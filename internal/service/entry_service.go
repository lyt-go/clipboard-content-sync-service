package service

import (
	"fmt"
	"sort"
	"time"
	"clipboard/internal/model"
	"clipboard/pkg/idgen"
)

// CreateEntry 校验并创建剪贴条目。
func (s *Service) CreateEntry(input model.Entry) (*model.Entry, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateEntry(&input); err != nil {
		return nil, err
	}
	s.log.Infof("create entry id=%s", input.ID)
	return &input, nil
}

// GetEntry 按 ID 查询剪贴条目。
func (s *Service) GetEntry(id string) (*model.Entry, error) {
	return s.store.GetEntry(id)
}

// ListEntries 按筛选条件分页查询剪贴条目。
func (s *Service) ListEntries(filter model.EntryFilter, page, size int) ([]*model.Entry, int, error) {
	all := s.store.ListEntries()
	matched := make([]*model.Entry, 0, len(all))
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
		return []*model.Entry{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateEntry 更新剪贴条目可编辑字段。
func (s *Service) UpdateEntry(id string, input model.Entry) (*model.Entry, error) {
	existing, err := s.store.GetEntry(id)
	if err != nil {
		return nil, err
	}
	existing.Title = input.Title
	existing.Content = input.Content
	existing.GroupID = input.GroupID
	existing.Tag = input.Tag
	existing.Size = input.Size
	existing.Kind = input.Kind
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateEntry(existing); err != nil {
		return nil, err
	}
	s.log.Infof("update entry id=%s", id)
	return existing, nil
}

// DeleteEntry 删除剪贴条目。
func (s *Service) DeleteEntry(id string) error {
	if err := s.store.DeleteEntry(id); err != nil {
		return err
	}
	s.log.Infof("delete entry id=%s", id)
	return nil
}

// TransitionEntry 执行状态流转。
func (s *Service) TransitionEntry(id, target string) (*model.Entry, error) {
	x, err := s.store.GetEntry(id)
	if err != nil {
		return nil, err
	}
	if target == "" {
		return nil, model.NewValidationError("status", "目标状态不能为空")
	}
	if !model.CanEntryTransition(x.Status, target) {
		return nil, model.NewValidationError("status", fmt.Sprintf("不允许从 %s 流转到 %s", x.Status, target))
	}
	x.Status = target
	x.UpdatedAt = time.Now()
	if err := s.store.UpdateEntry(x); err != nil {
		return nil, err
	}
	s.log.Infof("transition entry id=%s to=%s", id, target)
	return x, nil
}