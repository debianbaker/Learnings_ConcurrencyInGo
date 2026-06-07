/*
	 Benchmarking Context switching between 2 goroutines by the runtime scheduler 
	 Reference: Concurrency in Go Book
*/


package main

import (
	"testing"
	"sync"
)
func BenchmarkContextSwitching(b *testing.B){
	var wg sync.WaitGroup
	begin := make(chan struct{})
	c := make(chan struct{})

	sender := func(){
		defer wg.Done()
		<- begin
		for i := 0; i < b.N; i++{
			c <- struct{}{}
		}
	}

	receiver := func(){
		defer wg.Done()
		<- begin
		for i := 0; i < b.N; i++{
			<-c
		}
	}

	wg.Add(2)
	go sender()
	go receiver()
	b.StartTimer()
	close(begin)
	wg.Wait()
}