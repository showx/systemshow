package model

import "time"

// Service 表示一个 systemd 服务单元。
type Service struct {
	Name        string `json:"name"`
	LoadState   string `json:"load_state"`
	ActiveState string `json:"active_state"`
	SubState    string `json:"sub_state"`
	EnableState string `json:"enable_state"`
	Description string `json:"description,omitempty"`
	CanEnable   bool   `json:"can_enable"`
	BootEnabled bool   `json:"boot_enabled"`
}

// Snapshot 一次采集的完整快照。
type Snapshot struct {
	Services    []Service `json:"services"`
	CollectedAt time.Time `json:"collected_at"`
	Host        string    `json:"host,omitempty"`
}

// Stats 服务统计摘要。
type Stats struct {
	Total        int            `json:"total"`
	BootEnabled  int            `json:"boot_enabled"`
	CanEnable    int            `json:"can_enable"`
	Active       int            `json:"active"`
	Failed       int            `json:"failed"`
	ByEnable     map[string]int `json:"by_enable"`
	ByActive     map[string]int `json:"by_active"`
	TopEnabled   []NameCount    `json:"top_enabled,omitempty"`
	TopCanEnable []NameCount    `json:"top_can_enable,omitempty"`
}

// NameCount 名称计数（用于 Top 列表）。
type NameCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}
