package model

import "strings"

// IsBootEnabled 判断服务是否已设置开机自启。
func IsBootEnabled(enableState string) bool {
	switch strings.ToLower(enableState) {
	case "enabled", "enabled-runtime":
		return true
	default:
		return false
	}
}

// CanBeEnabled 判断服务是否可被 enable（当前未启用且未被 mask）。
func CanBeEnabled(enableState string) bool {
	switch strings.ToLower(enableState) {
	case "disabled", "disabled-runtime":
		return true
	default:
		return false
	}
}

// GetName 实现 collector.EnableChecker。
func (s Service) GetName() string { return s.Name }

// GetActiveState 实现 collector.EnableChecker。
func (s Service) GetActiveState() string { return s.ActiveState }

// IsBootEnabled 实现 collector.EnableChecker。
func (s Service) IsBootEnabled() bool { return s.BootEnabled }

// CanBeEnabled 实现 collector.EnableChecker。
func (s Service) CanBeEnabled() bool { return s.CanEnable }
