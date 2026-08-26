package service

import (
	"clipboard/internal/model"
)


// countsByStatus 按状态统计数量。
func countsByStatus[T any](items []T, getStatus func(T) string, statuses []string) map[string]int {
	m := make(map[string]int, len(statuses)+1)
	for _, s := range statuses {
		m[s] = 0
	}
	for _, it := range items {
		m[getStatus(it)]++
	}
	return m
}

// OverviewStats 返回全局概览统计。
func (s *Service) OverviewStats() map[string]interface{} {
	res := map[string]interface{}{}
	entrys := s.store.ListEntries()
	res["entry_total"] = len(entrys)
	res["entry_by_status"] = countsByStatus(entrys, func(x *model.Entry) string { return x.Status }, []string{"active", "archived", "pinned"})
	groups := s.store.ListGroups()
	res["group_total"] = len(groups)
	res["group_by_status"] = countsByStatus(groups, func(x *model.Group) string { return x.Status }, []string{"active", "archived"})
	tags := s.store.ListTags()
	res["tag_total"] = len(tags)
	res["tag_by_status"] = countsByStatus(tags, func(x *model.Tag) string { return x.Status }, []string{"active", "archived"})
	syncLogs := s.store.ListSyncLogs()
	res["syncLog_total"] = len(syncLogs)
	expiryRules := s.store.ListExpiryRules()
	res["expiryRule_total"] = len(expiryRules)
	res["expiryRule_by_status"] = countsByStatus(expiryRules, func(x *model.ExpiryRule) string { return x.Status }, []string{"enabled", "disabled"})
	devices := s.store.ListDevices()
	res["device_total"] = len(devices)
	res["device_by_status"] = countsByStatus(devices, func(x *model.Device) string { return x.Status }, []string{"online", "offline"})
	return res
}