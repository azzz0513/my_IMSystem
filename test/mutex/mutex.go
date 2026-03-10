package main

import "sync"

type myMutex struct {
	mu  sync.Mutex
	cnt int
}

func main() {
	var m myMutex
	m.mu.Lock()
	var m1 = &m // use pointer to avoid copying the Mutex (copying a Mutex after use causes corruption/deadlock)
	m.cnt++
	m.mu.Unlock()
	m1.mu.Lock()
	m1.cnt++
	m1.mu.Unlock()
	println(m.cnt, m1.cnt) // 输出: 2 2
}
