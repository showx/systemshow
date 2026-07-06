//go:build !linux

package collector

import (
	"fmt"
	"runtime"

	"github.com/showx/systemshow/internal/model"
)

// Collect 非 Linux 平台返回明确错误。
func Collect(f Filter) (*model.Snapshot, error) {
	return nil, fmt.Errorf("systemshow requires Linux with systemd (current: %s)", runtime.GOOS)
}
