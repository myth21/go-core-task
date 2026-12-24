package main

import (
	"fmt"
	"time"
	"math"
)

func main() {

	firstChannel := make (chan uint8)
	pipelineChannel := pipeline(firstChannel)
	numbers := []uint8{1,2,3,4}

	go func() {
		defer close(firstChannel)
		for _, number := range numbers {
			time.Sleep(1 * time.Second)
			firstChannel <- number
		}
	}()

	// Читаем значения из канала-конвеера до тех пор, пока канал не будет закрыт.
	for number := range pipelineChannel {
		fmt.Printf("Result %v\n", number)
	}

}

func pipeline(ch <-chan uint8) <-chan float64 {

	output := make(chan float64)

	go func() {
		defer close(output)
		for number := range ch {
			output <- handleNumberUint8(number)
		}
	}()

	return output
}

func handleNumberUint8(n uint8) float64 {
	number := float64(n)
	number = math.Pow(float64(n), 3)
	return number
}
