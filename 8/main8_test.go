package main

import (
    "fmt"
    "sync/atomic"
    "testing"
)

func TestSemaphoreWaitGroup(t *testing.T) {
    tests := []struct {
        name       string
        goroutines int
    }{
        {
            name:       "one goroutine",
            goroutines: 1,
        },
        {
            name:       "multiple goroutines",
            goroutines: 5,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            swg := NewSemaphoreWaitGroup(tt.goroutines)
            var completed atomic.Int64

            for i := 0; i < tt.goroutines; i++ {
                swg.Add()

                go func(id int) {
                    defer swg.Done()

                    fmt.Printf("Task %d finished\n", id)
                    completed.Add(1)
                }(i)
            }

            swg.Wait()

            if got := completed.Load(); got != int64(tt.goroutines) {
                t.Fatalf("expected %d completed tasks, got %d", tt.goroutines, got)
            }
        })
    }
}