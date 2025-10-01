package main

import (
	"context"
	"crypto/rand"
	"flag"
	"fmt"
	"math/big"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func RandStringSecure(n int) (string, error) {
	b := make([]byte, n)
	for i := range b {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(letters))))
		if err != nil {
			return "", err
		}
		b[i] = letters[num.Int64()]
	}
	return string(b), nil
}

func worker(ctx context.Context, id int, jobs <-chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case str, ok := <-jobs:
			if !ok {
				return
			}
			fmt.Printf("[worker %d] %s\n", id, str)
		}
	}
}

func main() {
	workers := flag.Int("workers", 2, "number of workers")
	flag.Parse()

	if *workers < 1 {
		fmt.Println("workers must be >= 1")
		os.Exit(2)
	}
	jobs := make(chan string)
	var wg sync.WaitGroup

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	for i := 0; i < *workers; i++ {
		wg.Add(1)
		go worker(ctx, i, jobs, &wg)
	}

	defer func() {
		close(jobs)
		wg.Wait()
		fmt.Println("Done")
	}()

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		str, err := RandStringSecure(*workers)
		if err != nil {
			fmt.Println("rand error:", err)
			time.Sleep(100 * time.Millisecond)
			continue
		}

		select {
		case <-ctx.Done():
			return
		case jobs <- str:
		}
	}
}
