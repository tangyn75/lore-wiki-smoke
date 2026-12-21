// Package store 提供文档回源存储。
package store

import "os"

// Source 是文档回源端口。
type Source interface {
	Load(key string) (string, error)
}

// FileStore 是文件系统回源实现（key 即文件名）。
type FileStore struct{ dir string }

// NewFileStore 构造目录回源实现。
func NewFileStore(dir string) *FileStore { return &FileStore{dir: dir} }

// Load 读取文件内容；不存在返回空串。
func (f *FileStore) Load(key string) (string, error) {
	b, err := os.ReadFile(f.dir + "/" + key)
	if err != nil {
		return "", nil
	}
	return string(b), nil
}
