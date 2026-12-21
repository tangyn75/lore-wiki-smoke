package cache

import "container/list"

// LRU 是容量受限的最近最少使用缓存。
type LRU struct {
	capacity int
	ll       *list.List
	items    map[string]*list.Element
}

type entry struct {
	key, val string
}

// Get 返回键对应值并提升新近度。
func (l *LRU) Get(key string) (string, bool) {
	if el, ok := l.items[key]; ok {
		l.ll.MoveToFront(el)
		return el.Value.(entry).val, true
	}
	return "", false
}

// Set 写入键值并按容量淘汰最旧条目。
func (l *LRU) Set(key, val string) {
	if el, ok := l.items[key]; ok {
		el.Value = entry{key, val}
		l.ll.MoveToFront(el)
		return
	}
	l.items[key] = l.ll.PushFront(entry{key, val})
	if l.ll.Len() > l.capacity {
		if back := l.ll.Back(); back != nil {
			delete(l.items, back.Value.(entry).key)
			l.ll.Remove(back)
		}
	}
}

// Remove 显式删除指定键（管理操作场景：文档被硬删时同步失效缓存）。
func (l *LRU) Remove(key string) {
	if el, ok := l.items[key]; ok {
		l.ll.Remove(el)
		delete(l.items, key)
	}
}
