package ThreadTest

import (
	"fmt"
	"sync"
)

// Counter 结构体:
type Counter struct {
	mu    sync.Mutex
	count int
}

// Increment
// 计数器 +1 (需要加锁)
func (c *Counter) Increment(num, times int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.count++
	fmt.Printf("第 %d 个叠加器第 %d 次叠加\n", num, times)
}

// Value int
// 返回当前值 (需要加锁)
func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.count
}
