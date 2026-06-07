/*
	 Reference: Concurrency in Go Book
	 Target: To find the stack size allocated to a goroutine
	 - Spinning up multiple goroutines and just let them wait indefinitely on the channel.
	 - We are just keeping a number of them in memory for memory measurement.
	 - When measuring per-unit cost in the presence of fixed overhead:
		Small N: Dominated by overhead
		Large N: Overhead becomes negligible percentage
		Limit as N→∞: True per-unit cost
		where N = no.of spawned goroutines.
	 - Overhead is due to other stacks like of Go runtime, GC.
*/


package main

import (
	"runtime"
	"fmt"
	"sync"
)

// 

func main(){
	memConsumed := func() uint64{
		runtime.GC()
		var s runtime.MemStats
		runtime.ReadMemStats(&s)
		return s.StackInuse
	}
	var c <-chan interface{}
	var wg sync.WaitGroup
	noop := func (){ wg.Done(); 
				// var b1 [1024]byte -> creating multiple such variables asks the runtime to increase stack size
										// 2KB -> 4KB -> 8KB ... in this manner
				// fmt.Println(b1[0])
				 <-c}

	const numGoroutines = 1000  // start decreasing this number, you'll see incremental deviation from 2KB.
	wg.Add(numGoroutines)
	before := memConsumed()
	for i := numGoroutines; i > 0; i--{
		go noop()
	}
	wg.Wait()
	after := memConsumed()
	fmt.Printf("%.3fkb", float64(after-before)/numGoroutines/1024)
}