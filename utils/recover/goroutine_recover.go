package recover

import (
	"fmt"
	"sync"
)

// 协程recover处理并发等待组
func Handle(handlers ...func() error) (err error) {
	var wg sync.WaitGroup
	for _, f := range handlers {
		wg.Add(1)
		go func(handler func() error) {
			defer func() {
				if r := recover(); r != nil {
					fmt.Println(r)
				}
				wg.Done()
			}()
			e := handler()
			if e != nil {
				err = e
			}
		}(f)
	}
	wg.Wait()
	return
}
