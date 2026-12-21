// Package cache 提供带单飞去重的 LRU 文档缓存。
package cache

import (
	"sync"

	"wikismoke/store"
)

// Service 组合缓存与回源存储，对外提供 Get 接口。
type Service struct {
	lru    *LRU
	source store.Source
	mu     sync.Mutex
	infly  map[string]*call
}

type call struct {
	wg  sync.WaitGroup
	val string
	err error
}

// NewLRU 构造指定容量（字节）的缓存。
func NewLRU(capacity int) *LRU { return &LRU{capacity: capacity} }

// NewService 组合缓存服务。
func NewService(lru *LRU, source store.Source) *Service {
	return &Service{lru: lru, source: source, infly: map[string]*call{}}
}

// Get 返回文档内容：先查缓存，未命中回源并填充。
func (s *Service) Get(key string) (string, error) {
	if v, ok := s.lru.Get(key); ok {
		return v, nil
	}
	s.mu.Lock()
	if c, ok := s.infly[key]; ok {
		s.mu.Unlock()
		c.wg.Wait()
		return c.val, c.err
	}
	c := &call{}
	s.infly[key] = c
	s.mu.Unlock()
	c.wg.Add(1)
	val, err := s.source.Load(key)
	c.val, c.err = val, err
	c.wg.Done()
	s.mu.Lock()
	delete(s.infly, key)
	s.lru.Set(key, val)
	s.mu.Unlock()
	return val, err
}
