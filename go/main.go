package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"sync"
	"time"
)

//go:noinline
func touch(b []byte, i int) {
	for j := range b {
		b[j] = byte(i + j)
	}
}

//go:noinline
func sum(b []byte) (s int) {
	for _, x := range b {
		s += int(x)
	}
	return
}
func idle(wg *sync.WaitGroup) { time.Sleep(10 * time.Second); wg.Done() }
func b1k(wg *sync.WaitGroup, i int) {
	var b [1024]byte
	touch(b[:], i)
	time.Sleep(10 * time.Second)
	if sum(b[:]) < 0 {
		panic(1)
	}
	wg.Done()
}
func b4k(wg *sync.WaitGroup, i int) {
	var b [4096]byte
	touch(b[:], i)
	time.Sleep(10 * time.Second)
	if sum(b[:]) < 0 {
		panic(1)
	}
	wg.Done()
}

//go:noinline
func work4k(i int) {
	var b [4096]byte
	touch(b[:], i)
	if sum(b[:]) < 0 {
		panic(1)
	}
}
func brief(wg *sync.WaitGroup, i int) { work4k(i); time.Sleep(10 * time.Second); wg.Done() }

var pool = sync.Pool{New: func() any { return new([4096]byte) }}

func pooled(wg *sync.WaitGroup, i int) {
	b := pool.Get().(*[4096]byte)
	touch(b[:], i)
	if sum(b[:]) < 0 {
		panic(1)
	}
	pool.Put(b)
	time.Sleep(10 * time.Second)
	wg.Done()
}
func main() {
	n, _ := strconv.Atoi(os.Args[1])
	m := os.Args[2]
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		switch m {
		case "idle":
			go idle(&wg)
		case "1k":
			go b1k(&wg, i)
		case "4k":
			go b4k(&wg, i)
		case "pool":
			go pooled(&wg, i)
		case "brief":
			go brief(&wg, i)
		}
	}
	var a runtime.MemStats
	if len(os.Args) > 3 {
		time.Sleep(3 * time.Second)
		runtime.ReadMemStats(&a)
		fmt.Printf("alive=%d stacks=%d MB per task=%d bytes GCs=%d ", runtime.NumGoroutine()-1, a.StackInuse/1000000, a.StackInuse/uint64(n), a.NumGC)
	}
	wg.Wait()
	s, _ := os.ReadFile("/proc/self/status")
	hwm(s)
}
func hwm(s []byte) {
	var out string
	for _, l := range split(string(s)) {
		if len(l) > 5 && l[:5] == "VmHWM" {
			out = l
		}
	}
	fmt.Println(out)
}
func split(s string) (r []string) {
	c := ""
	for _, x := range s {
		if x == '\n' {
			r = append(r, c)
			c = ""
		} else {
			c += string(x)
		}
	}
	return
}
