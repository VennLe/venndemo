package net

import (
	"context"
	"syscall"
	"time"
)

type ListenConfig0 struct {
	Control         func(network, address string, c syscall.RawConn) error
	keepAlive       time.Duration
	keepAliveConfig KeepAliveConfig0
}

func (lc *ListenConfig0) Listen(ctx context.Context, network, Address string) (Listener0, error) {

}
