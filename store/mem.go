package store

import "sync"

// MemStore 是内存回源实现（测试与无盘环境）。
type MemStore struct {
	mu sync.Mutex
	m  map[string]string
}

// NewMemStore 构造内存回源实现。
func NewMemStore() *MemStore { return &MemStore{m: map[string]string{}} }

// Put 写入文档内容。
func (m *MemStore) Put(key, val string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.m[key] = val
}

// Load 实现回源端口。
func (m *MemStore) Load(key string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.m[key], nil
}
