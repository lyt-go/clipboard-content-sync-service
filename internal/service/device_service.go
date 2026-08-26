package service

import (
	"fmt"
	"sort"
	"time"
	"clipboard/internal/model"
	"clipboard/pkg/idgen"
)

// CreateDevice 校验并创建设备。
func (s *Service) CreateDevice(input model.Device) (*model.Device, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateDevice(&input); err != nil {
		return nil, err
	}
	s.log.Infof("create device id=%s", input.ID)
	return &input, nil
}

// GetDevice 按 ID 查询设备。
func (s *Service) GetDevice(id string) (*model.Device, error) {
	return s.store.GetDevice(id)
}

// ListDevices 按筛选条件分页查询设备。
func (s *Service) ListDevices(filter model.DeviceFilter, page, size int) ([]*model.Device, int, error) {
	all := s.store.ListDevices()
	matched := make([]*model.Device, 0, len(all))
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
		return []*model.Device{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateDevice 更新设备可编辑字段。
func (s *Service) UpdateDevice(id string, input model.Device) (*model.Device, error) {
	existing, err := s.store.GetDevice(id)
	if err != nil {
		return nil, err
	}
	existing.Name = input.Name
	existing.Platform = input.Platform
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateDevice(existing); err != nil {
		return nil, err
	}
	s.log.Infof("update device id=%s", id)
	return existing, nil
}

// DeleteDevice 删除设备。
func (s *Service) DeleteDevice(id string) error {
	if err := s.store.DeleteDevice(id); err != nil {
		return err
	}
	s.log.Infof("delete device id=%s", id)
	return nil
}

// TransitionDevice 执行状态流转。
func (s *Service) TransitionDevice(id, target string) (*model.Device, error) {
	x, err := s.store.GetDevice(id)
	if err != nil {
		return nil, err
	}
	if target == "" {
		return nil, model.NewValidationError("status", "目标状态不能为空")
	}
	if !model.CanDeviceTransition(x.Status, target) {
		return nil, model.NewValidationError("status", fmt.Sprintf("不允许从 %s 流转到 %s", x.Status, target))
	}
	x.Status = target
	x.UpdatedAt = time.Now()
	if err := s.store.UpdateDevice(x); err != nil {
		return nil, err
	}
	s.log.Infof("transition device id=%s to=%s", id, target)
	return x, nil
}