package fixture

import "time"

// A presentation package may run goroutines and read the clock.
func stamp() int64 {
	ch := make(chan int64)
	go func() { ch <- time.Now().Unix() }()
	return <-ch
}
