package service

import (
	"sort"
	"time"
	"clipboard/internal/model"
	"clipboard/pkg/idgen"
)

// CreateSyncLog 校验并创建同步记录。
func (s *Service) CreateSyncLog(input model.SyncLog) (*model.SyncLog, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateSyncLog(&input); err != nil {
		return nil, err
	}
	s.log.Infof("create syncLog id=%s", input.ID)
	return &input, nil
}

// GetSyncLog 按 ID 查询同步记录。
func (s *Service) GetSyncLog(id string) (*model.SyncLog, error) {
	return s.store.GetSyncLog(id)
}

// ListSyncLogs 按筛选条件分页查询同步记录。
func (s *Service) ListSyncLogs(filter model.SyncLogFilter, page, size int) ([]*model.SyncLog, int, error) {
	all := s.store.ListSyncLogs()
	matched := make([]*model.SyncLog, 0, len(all))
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
		return []*model.SyncLog{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateSyncLog 更新同步记录可编辑字段。
func (s *Service) UpdateSyncLog(id string, input model.SyncLog) (*model.SyncLog, error) {
	existing, err := s.store.GetSyncLog(id)
	if err != nil {
		return nil, err
	}
	existing.DeviceID = input.DeviceID
	existing.EntryCount = input.EntryCount
	existing.ErrorMsg = input.ErrorMsg
	existing.Action = input.Action
	existing.SyncStatus = input.SyncStatus
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateSyncLog(existing); err != nil {
		return nil, err
	}
	s.log.Infof("update syncLog id=%s", id)
	return existing, nil
}

// DeleteSyncLog 删除同步记录。
func (s *Service) DeleteSyncLog(id string) error {
	if err := s.store.DeleteSyncLog(id); err != nil {
		return err
	}
	s.log.Infof("delete syncLog id=%s", id)
	return nil
}
