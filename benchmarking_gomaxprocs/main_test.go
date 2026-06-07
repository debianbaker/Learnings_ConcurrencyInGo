package main

import (
	"fmt"
	"runtime"
	"sync"
	"testing"
)

func BenchmarkConcurrency(b *testing.B) {

	numCPU := runtime.NumCPU()
	fmt.Printf("Available CPU cores: %d\n", numCPU)
	fmt.Printf("Current GOMAXPROCS: %d\n", runtime.GOMAXPROCS(0))

	processors := []int{1, numCPU/2, numCPU, numCPU*2}

	for _, procs := range processors{

		b.Run(fmt.Sprintf("Procs=%d", procs), func(k *testing.B){
			runtime.GOMAXPROCS(procs)

			var wg sync.WaitGroup
			for bench := 0; bench < k.N; bench++{
				for i := 0; i < 100; i++{
					wg.Add(1)
					go func(){
						defer wg.Done()
						sum := 0
						for j := 0; j < 100000; j++{
							sum += j
						}
					}()
				}
				wg.Wait()
			}
		})
	}
}