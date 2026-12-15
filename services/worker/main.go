package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	interval := 5 * time.Second
	log.Printf("worker started, interval=%s", interval)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	for {
		select {
		case <-ticker.C:
			log.Printf("worker tick at %s", time.Now().UTC().Format(time.RFC3339))
		case sig := <-stop:
			log.Printf("worker stopping, signal=%s", sig)
			return
		}
	}
}
