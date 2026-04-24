package main

import (
	cache2 "github.com/patrickmn/go-cache"
	"golang.org/x/sync/singleflight"
	"time"
)

// 缓存命中则直接获取，没有命中则设置
type GetMissSet struct {
	sg    *singleflight.Group
	cache cacheInterface
}

type errorInCache struct {
	error
}

func WrapErrorInCache(err error) *errorInCache {
	return &errorInCache{err}
}

// NewGetMissSet构造函数
func NewGetMissSet(cache cacheInterface) *GetMissSet {
	return &GetMissSet{
		sg:    &singleflight.Group{},
		cache: cache,
	}
}

// NewDefaultCache 构造，默认采用go-cahe
func NewDefaultCache() *GetMissSet {
	return NewGetMissSet(GoCacheAdapt(cache2.New(time.Minute, 10*time.Minute)))
}

func isErrorInCache(err error) bool {
	_, ok := err.(*errorInCache)
	return ok
}

func fromErrorInCache(err error) error {
	if err == nil {
		return nil
	} else if v, ok := err.(*errorInCache); ok {
		return v.error
	}
	return err
}

type cacheInterface interface {
	Get(key string) (*cacheObject, bool)
	Set(key string, obj *cacheObject, d time.Duration) error
	Delete(key string)
}

type cacheObject struct {
	val any
	err error
}

type _goCacgeAdapt struct {
	cache *cache2.Cache
}

func (g *_goCacgeAdapt) Get(key string) (*cacheObject, bool) {
	val, ok := g.cache.Get(key)
	if !ok {
		return nil, false
	}
	return val.(*cacheObject), true
}

func (g *_goCacgeAdapt) Set(key string, obj *cacheObject, d time.Duration) error {
	g.cache.Set(key, obj, d)
	return nil
}

func (g *_goCacgeAdapt) Delete(key string) {
	g.cache.Delete(key)
}

func GoCacheAdapt(cache *cache2.Cache) cacheInterface {
	return &_goCacgeAdapt{cache: cache}
}

func (g *GetMissSet) GetMissSet(key string, f func() (any, error), d time.Duration) (any, error) {
	val, ok := g.cache.Get(key)
	if ok {
		if val.err != nil {
			return nil, val.err
		}
		return val.val, nil
	}
	// 防止缓存失效被击穿
	v, err, _ := g.sg.Do(key, f)
	if err != nil {
		if !isErrorInCache(err) {
			return nil, err
		}
		val = &cacheObject{val: nil, err: fromErrorInCache(err)}
	} else {
		val = &cacheObject{val: v, err: nil}
	}
	if err := g.cache.Set(key, val, d); err != nil {
		return nil, err
	}
	return val.val, val.err
}

func main() {
}
