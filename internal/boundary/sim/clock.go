// Package sim chứa bản giả lập của các tác nhân bên ngoài, dùng cho test và demo
// (spec §1.2: "khi demo, thiết bị được giả lập").
package sim

import (
	"sync"
	"time"
)

// FakeClock là đồng hồ giả, chỉ chạy khi được tua bằng Set hoặc Advance.
// An toàn khi dùng từ nhiều goroutine.
type FakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func NewFakeClock(start time.Time) *FakeClock { return &FakeClock{now: start} }

func (c *FakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

// Set đặt đồng hồ về thời điểm t.
func (c *FakeClock) Set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = t
}

// Advance tua đồng hồ thêm d.
func (c *FakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}
