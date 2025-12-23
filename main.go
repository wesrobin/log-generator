package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

const addr = "0.0.0.0:8080"

func main() {
	flag.Parse()
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds | log.Lshortfile) // Logs of format yyyy/mm/dd hh:mm:ss *.go:23 'log'

	for i := range 100 {
		log.Printf("Test log before ready %d", i)
		time.Sleep(100*time.Millisecond)
	}

	log.Println("Starting Log Generator [test]")

	// Set up routes
	http.HandleFunc("/run", run)
	http.HandleFunc("/health", healthcheck)
	http.HandleFunc("/ready", readycheck)

	// Handle graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		log.Println("Shutting down...")
		os.Exit(0)
	}()

	log.Printf("Server starting on %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

func run(w http.ResponseWriter, r *http.Request) {
	tickerDur := time.Millisecond * 10
	if waitDur := r.URL.Query().Get("wait"); waitDur != "" {
		dInt, _ := strconv.Atoi(waitDur)
		if dInt != 0 {
			tickerDur = time.Millisecond * time.Duration(dInt)
		}
	}

	// Cause OOM
		// A map to hold the allocated data indefinitely.
	cache := make(map[int]int)

	// Keep allocating memory in an infinite loop.
	for i := 0; ; i++ {
		cache[i] = i
		// Optional: Print occasionally to track progress
		if i%100000 == 0 {
			log.Printf("Allocated %d items\n", i)
		}
	}

	tick := time.NewTicker(tickerDur)
	defer tick.Stop()

	for i := range 200 {
		<-tick.C
		log.Printf("%v: %d", time.Now().Format(time.RFC3339Nano), i)
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(""))
}

func healthcheck(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte(""))
	if err != nil {
		log.Println("write:", err)
	}
}

func readycheck(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte(""))
	if err != nil {
		log.Println("write:", err)
	}
}
