# wikismoke

Code->Wiki 增量冒烟参考仓：文档缓存服务（多包结构）。

## 结构
- `cache/`：LRU 缓存与单飞去重
- `store/`：持久化存储接口与文件实现
- `main.go`：装配入口
