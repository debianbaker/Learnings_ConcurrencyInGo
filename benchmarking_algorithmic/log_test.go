/* 
	Benchmarking function with different loads
	Algorithm of function process follows O(log base 2 N)
	On running the benchmark, we find for every 10x in input, difference in time/op is nearly constant.
*/

package main

import (
	"testing"
	"math"
	"fmt"
)

func BenchmarkProcess(b *testing.B){
	sizes := []int{1, 10, 100, 1000, 10000}
	for _, size := range sizes{
		b.Run(fmt.Sprintf("size=%d",size), func (k *testing.B){   // sub-benchmarking to test by using multiple N.
			for i := 0; i < k.N; i++{
				process(size)
			}
		})
	}
}

func process(n int){
	sum := 0
    for i := 0; i < int(math.Floor(math.Log2(float64(n)))); i++ {
       sum += i
    }
}