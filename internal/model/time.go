package model

import "time"

// Now 返回当前时间，便于测试时替换。
func Now() time.Time {
	return time.Now()
}
