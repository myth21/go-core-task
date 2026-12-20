package main

import (
	"fmt"
	"math/rand"
)

func main() {
	channelWithNumber := generateRandomNumbers(12)

	// range для канала автоматически выполняет чтение на каждой итерации, типа number := <-channelWithNumber
	// range по каналу не знает, сколько значений будет отправлено, он ждёт, пока канал закроется, поэтому нам и нужен close(channel) в генераторе
	for number := range channelWithNumber {
		fmt.Printf("Random number: %v\n", number)
	}
}

func generateRandomNumbers(count int) <-chan int {

	channel := make(chan int)

	if count < 1 {
		close(channel)
		return channel
	}

	go func() {
		for i := 0; i < count; i++ {
			channel <- rand.Int()
		}
		close(channel)
	}()

	return channel
}
