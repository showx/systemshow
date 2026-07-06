package collector

// Filter 采集过滤条件。
type Filter struct {
	Name       string // 名称子串匹配
	BootOnly   bool   // 仅开机自启（enabled）
	CanEnable  bool   // 仅可启用的服务
	ActiveOnly bool   // 仅运行中
	FailedOnly bool   // 仅失败
}

// Match 判断服务是否满足过滤条件。
func Match(s EnableChecker, f Filter) bool {
	if f.Name != "" && !containsFold(s.GetName(), f.Name) {
		return false
	}
	if f.BootOnly && !s.IsBootEnabled() {
		return false
	}
	if f.CanEnable && !s.CanBeEnabled() {
		return false
	}
	if f.ActiveOnly && s.GetActiveState() != "active" {
		return false
	}
	if f.FailedOnly && s.GetActiveState() != "failed" {
		return false
	}
	return true
}

// EnableChecker 供 Filter 使用的最小接口。
type EnableChecker interface {
	GetName() string
	GetActiveState() string
	IsBootEnabled() bool
	CanBeEnabled() bool
}

func containsFold(s, sub string) bool {
	if sub == "" {
		return true
	}
	sRunes := []rune(s)
	subRunes := []rune(sub)
	if len(subRunes) > len(sRunes) {
		return false
	}
	for i := 0; i <= len(sRunes)-len(subRunes); i++ {
		if equalFoldRunes(sRunes[i:i+len(subRunes)], subRunes) {
			return true
		}
	}
	return false
}

func equalFoldRunes(a, b []rune) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		ra, rb := a[i], b[i]
		if ra >= 'A' && ra <= 'Z' {
			ra += 'a' - 'A'
		}
		if rb >= 'A' && rb <= 'Z' {
			rb += 'a' - 'A'
		}
		if ra != rb {
			return false
		}
	}
	return true
}
