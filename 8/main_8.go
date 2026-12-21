package main

import (
	"fmt"
	"math/rand"
	"sync/atomic"
	"time"
)

type SemaphoreWaitGroup struct {
	channel chan struct{}
	counter atomic.Int64
}

func NewSemaphoreWaitGroup(serviceChannelCount int) *SemaphoreWaitGroup {
	return &SemaphoreWaitGroup{
		channel: make(chan struct{}, serviceChannelCount),
	}
}

// Add регистрирует одну новую задачу (увеличивает счётчик на 1).
// Метод не принимает параметр delta: каждое обращение добавляет ровно одну задачу.
// Вызывать Add() нужно до запуска соответствующей горутины и до вызова Wait().
func (swg *SemaphoreWaitGroup) Add() {
	swg.counter.Add(1)
}

// Вызывать только после выполнения зарегистрированной работы в Add().
// Количество вызовов Done() не должно превышать количество Add().
func (swg *SemaphoreWaitGroup) Done() {
	swg.counter.Add(-1)
	swg.channel <- struct{}{}
}

// После начала Wait() новые вызовы Add() не допускаются.
func (swg *SemaphoreWaitGroup) Wait() {
	counter := swg.counter.Load()
	for i := int64(0); i < counter; i++ {
		<-swg.channel
	}
}

func main() {

	tasks := 3

	//var wg sync.WaitGroup
	semaphore := NewSemaphoreWaitGroup(tasks)

	for range tasks {
		//wg.Add(1)
		semaphore.Add()

		go func() {
			//defer wg.Done()
			defer semaphore.Done()

			workTime := time.Duration(rand.Intn(4)+1) * time.Second
			fmt.Printf("Processing time %d sec\n", int(workTime.Seconds()))
			time.Sleep(workTime)
		}()
	}

	//wg.Wait()
	semaphore.Wait()

	fmt.Println("Done")

}
