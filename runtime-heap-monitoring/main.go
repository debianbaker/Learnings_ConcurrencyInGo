/*
	https://reintech.io/blog/introduction-to-gos-runtime-package-memory-management-performance 
	All thanks to this Awesome article, and to Concurrency in Go Book!
*/

/*
	Terms - Live Analysis, Ticker, runtime MemStats
*/

package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)
func main(){
	var wg sync.WaitGroup
	wg.Add(1)
	stop := make (chan struct{})
	go monitor(&wg, stop)
	for i := 1; i <= 10; i++{
		// Every iteration runs a GC cycle
		// In Loop 1, initially NextGC: 4MB, so when heap becomes 100MB, GC runs
		// GC sees Oh! 100MB live object space, so NextGC becomes 200MB. (By formula)
		// In Loop 2, +100MB = 200MB, so GC runs again, and clears out previous unreferenced 100 MB.
		// And this repeats.
		data := make([]byte, 100*1024*1024) // 100 MB size in heap allocated
		_ = data
		time.Sleep(2*time.Second)
		runtime.KeepAlive(data) // If removed, Go compiler tells GC before sleep starts, to ignore the
								// stack pointer, and thereby sweeping it.
	}
	close(stop)
	wg.Wait()
}

func monitor(wg *sync.WaitGroup, stop <-chan struct{}){
	defer wg.Done()
	ticker := time.NewTicker(5*time.Second)
	for{
		select{
		case <- ticker.C:
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			now := time.Now()
			fmt.Printf("[%d:%d:%d], Alloc: %d MB, NumGC: %d, NextGC: %d MB\n", 
			now.Hour(), now.Minute(), now.Second(),
			m.Alloc/1024/1024,
			m.NumGC, 
			m.NextGC/1024/1024)
		case <- stop:
			return
		}
	}
}