package main

import (
	"errors"
	"fmt"
	"time"
)

func firstOrTimeout(ch <-chan string, d time.Duration) (string, error) {
	select {
	case value, ok := <-ch:
		if !ok {
			return "", errors.New("channel closed")
		}
		return value, nil
	case <-time.After(d):
		return "", errors.New("timeout")
	}
}

func main() {
	ch := make(chan string, 1)
	ch <- "Hello"
	value, err := firstOrTimeout(ch, time.Second)
	fmt.Println(value, err)
	value, err = firstOrTimeout(ch, time.Second)
	fmt.Println(value, err)
}
