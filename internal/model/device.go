package model

import (
	"strings"
	"time"
)

const DeviceStatusOnline = "online"
const DeviceStatusOffline = "offline"

// Device 设备。
type Device struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Platform string `json:"platform"`
	Status string `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *Device) Validate() error {
	x.Name = strings.TrimSpace(x.Name)
	if x.Name == "" {
		return NewValidationError("name", "名称不能为空")
	}
	if x.Status == "" {
		x.Status = DeviceStatusOffline
	}
	if x.Status != DeviceStatusOnline && x.Status != DeviceStatusOffline {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

// DeviceFilter 列表筛选条件。
type DeviceFilter struct {
	Platform string
	Status string
	Keyword string
}

func (f DeviceFilter) Match(x *Device) bool {
	if f.Platform != "" && x.Platform != f.Platform {
		return false
	}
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

var deviceTransitions = map[string]map[string]bool{
	DeviceStatusOnline: {DeviceStatusOffline: true},
	DeviceStatusOffline: {DeviceStatusOnline: true},
}

func CanDeviceTransition(from, to string) bool {
	if m, ok := deviceTransitions[from]; ok {
		return m[to]
	}
	return false
}