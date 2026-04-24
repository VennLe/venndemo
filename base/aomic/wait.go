package aomic

import "sync/atomic"

type WaitCache struct {
	wait  chan struct{}
	ready atomic.Bool
	value atomic.Value
}

func NewWaitCache() *WaitCache {
	return &WaitCache{wait: make(chan struct{})}
}

func (c *WaitCache) Get() any {
	if !c.ready.Load() {
		<-c.wait
	}
	return c.value.Load()
}

func (c *WaitCache) Set(value any) {
	c.value.Store(value)
	if c.ready.CompareAndSwap(false, true) {
		close(c.wait)
	}
}
