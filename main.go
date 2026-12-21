// wikismoke 文档缓存服务的装配入口。
package main

import (
	"fmt"

	"wikismoke/cache"
	"wikismoke/store"
)

func main() {
	s := store.NewFileStore("data.bin")
	c := cache.NewLRU(1024)
	svc := cache.NewService(c, s)
	fmt.Println(svc.Get("demo"))
}
