package main

import (
	"sync"
	"time"

	"github.com/rs/zerolog/log"
)

func main() {
	c := make(chan int)

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		for count, timeout := 1, time.After(5*time.Second); ; count++ {
			select {
			case c <- count:
				time.Sleep(500 * time.Millisecond)
			case <-timeout:
				close(c)
				return
			}
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for v := range c {
			log.Info().Msgf("Received a value from channel %d", v)
		}
	}()

	wg.Wait()
}
