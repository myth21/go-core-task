package main

import (
	"fmt"
	"sync"
	"time"
)

/*
Fan-in объединение нескольких входных каналов в один выходной.
*/
func main() {
	ch1 := make(chan int)
	ch2 := make(chan int)
	ch3 := make(chan int)

	go func() {
		time.Sleep(1 * time.Second)
		ch1 <- 1
		time.Sleep(1 * time.Second)
		ch1 <- 11
		time.Sleep(1 * time.Second)
		ch1 <- 111
		close(ch1)
	}()

	go func() {
		ch2 <- 2
		close(ch2)
	}()

	go func() {
		ch3 <- 3
		close(ch3)
	}()

	channels := []<-chan int{ch1, ch2, ch3}
	mergedChannel := mergeChannels(channels)

	// Читаем объединённый канал до его закрытия.
	for ch := range mergedChannel {
		fmt.Printf("Output: %v\n", ch)
	}
}

func mergeChannels(channels []<-chan int) <-chan int {
	mergedChannel := make(chan int)

	var wg sync.WaitGroup

	// Workers
	for _, ch := range channels {
		wg.Add(1)

		go func(channel <-chan int) {
			defer wg.Done()

			// Читаем входной канал до его закрытия
			for v := range channel {
				// Передаём полученное значение в общий выходной канал.
				mergedChannel <- v
			}
		}(ch)
	}

	// Отдельная горутина ожидает завершения всех обработчиков.
	go func() {
		wg.Wait()
		// Все обработчики завершили работу, поэтому теперь безопасно закрыть общий канал.
		close(mergedChannel)
	}()

	// Возвращаем канал сразу, не дожидаясь завершения обработчиков.
	return mergedChannel
}
