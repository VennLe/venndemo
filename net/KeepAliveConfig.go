package net

import (
	"time"
)

type KeepAliveConfig0 struct {
	Enable   bool
	Idle     time.Duration
	Interval time.Duration
	Count    int
}
