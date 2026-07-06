//go:build linux

package manager

import (
	"fmt"
	"os/exec"
	"strings"
)

// Enable 设置服务开机自启。
func Enable(unit string) (string, error) {
	return runSystemctl("enable", normalizeUnit(unit))
}

// Disable 取消服务开机自启。
func Disable(unit string) (string, error) {
	return runSystemctl("disable", normalizeUnit(unit))
}

// Start 启动服务。
func Start(unit string) (string, error) {
	return runSystemctl("start", normalizeUnit(unit))
}

// Stop 停止服务。
func Stop(unit string) (string, error) {
	return runSystemctl("stop", normalizeUnit(unit))
}

func normalizeUnit(unit string) string {
	unit = strings.TrimSpace(unit)
	if unit == "" {
		return unit
	}
	if !strings.HasSuffix(unit, ".service") {
		unit += ".service"
	}
	return unit
}

func runSystemctl(args ...string) (string, error) {
	cmd := exec.Command("systemctl", args...)
	out, err := cmd.CombinedOutput()
	detail := strings.TrimSpace(string(out))
	if err != nil {
		if detail == "" {
			return "", fmt.Errorf("systemctl %s: %w", strings.Join(args, " "), err)
		}
		return detail, fmt.Errorf("systemctl %s: %s: %w", strings.Join(args, " "), detail, err)
	}
	return detail, nil
}
