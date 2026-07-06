//go:build !linux

package manager

import (
	"fmt"
	"runtime"
)

func notSupported() error {
	return fmt.Errorf("system service management requires Linux with systemd (current: %s)", runtime.GOOS)
}

// Enable 设置服务开机自启。
func Enable(unit string) (string, error) {
	return "", notSupported()
}

// Disable 取消服务开机自启。
func Disable(unit string) (string, error) {
	return "", notSupported()
}

// Start 启动服务。
func Start(unit string) (string, error) {
	return "", notSupported()
}

// Stop 停止服务。
func Stop(unit string) (string, error) {
	return "", notSupported()
}
