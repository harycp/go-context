package main

import (
	"context"
	"fmt"
	"testing"
	"runtime"
	"time"
)

func TestContext(t *testing.T) {
	background := context.Background()
	fmt.Println(background)

	todo := context.TODO()
	fmt.Println(todo)
}

func TestContextWithValue(t *testing.T) {
	contextA := context.Background()

	// format context.WithValue(parentContext, key, value)

	contextB := context.WithValue(contextA, "b", "Value B")
	contextC := context.WithValue(contextB, "c", "Value C")
	
	contextD := context.WithValue(contextC, "d", "Value D")
	contextE := context.WithValue(contextD, "E", "Value E")
	
	contextF := context.WithValue(contextE, "f", "Value F")

	fmt.Println(contextA)
	fmt.Println(contextB)
	fmt.Println(contextC)
	fmt.Println(contextD)
	fmt.Println(contextE)
	fmt.Println(contextF)

	// Mengambil value
	fmt.Println(contextA.Value("b")) // Ini akan nill, karena contextA tidak memiliki value dengan key "b"
	fmt.Println(contextC.Value("b")) // Ini akan mengembalikan "Value B", karena contextC memiliki parent contextB yang memiliki value dengan key "b"
	fmt.Println(contextC.Value("c")) // Ini akan mengembalikan "Value C", karena contextC memiliki value dengan key "c"
	fmt.Println(contextF.Value("a")) // Ini akan nill, karena contextF tidak memiliki value dengan key "a" dan tidak ada parent context yang memiliki value dengan key "a"
	// konteks a itu kosong.
}   

func CreateCounter(ctx context.Context) chan int {
	destination := make(chan int)

	go func() {
		defer close(destination)

		counter := 1
		for {
			select {
			case <-ctx.Done():
				return
			default:
				destination <- counter
				counter++
			}
		}
	}()

	return destination
}

func TestContextWithCancel(t *testing.T) {
	fmt.Println("Total Goroutine:", runtime.NumGoroutine()) // 2
	
	parent := context.Background()
	ctx, cancel := context.WithCancel(parent)
	
	destination := CreateCounter(ctx)

	fmt.Println("Total Goroutine:", runtime.NumGoroutine()) // 3

	for n := range destination {
		fmt.Println("Counter:", n) 
		if n == 10 {
			break
		}
	}
	cancel()

	time.Sleep(2 * time.Second)
	
	fmt.Println("Total Goroutine:", runtime.NumGoroutine()) // 2

	// kenapa bisa berkurang? 
	// karena kita sudah memanggil cancel() yang akan menghentikan goroutine yang berjalan di CreateCounter
}

func TestContextWithTimeout(t *testing.T) {
	fmt.Println("Total Goroutine:", runtime.NumGoroutine()) // 2
	
	parent := context.Background()
	ctx, cancel := context.WithTimeout(parent, 5 * time.Second)
	
	defer cancel() // untuk memastikan cancel() dipanggil walaupun timeout belum habis
	
	destination := CreateCounter(ctx)
	fmt.Println("Total Goroutine:", runtime.NumGoroutine()) // 3

	for n := range destination {
		fmt.Println("Counter:", n) 
	}

	fmt.Println("Total Goroutine:", runtime.NumGoroutine()) // 2
}

func TestContextWithDeadline(t *testing.T) {
	fmt.Println("Total Goroutine:", runtime.NumGoroutine()) // 2
	
	parent := context.Background()
	ctx, cancel := context.WithDeadline(parent, time.Now().Add(5 * time.Second)) // 5 detik dari sekarang
	
	defer cancel()
	
	destination := CreateCounter(ctx)
	fmt.Println("Total Goroutine:", runtime.NumGoroutine()) // 3

	for n := range destination {
		fmt.Println("Counter:", n) 
	}

	fmt.Println("Total Goroutine:", runtime.NumGoroutine()) // 
}