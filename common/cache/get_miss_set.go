package cache

import (
	"golang.org/x/sync/singleflight"
	"time"
)

type cacheInterface interface {
	Get(k string) *cacheObject
	Set(k string, v *cacheObject, d time.Duration)
	Delete(k string)
}

type GetMissSet struct {
	cach cacheInterface
	sf   *singleflight.Group
}

type cacheObject struct {
	value any
	err   error
}
