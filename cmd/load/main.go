package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

const (
	baseURL           = "http://localhost:8080"
	numWorkers        = 50
	requestsPerWorker = 20
)

type pairPayload struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type statsResponse struct {
	Requests      int64 `json:"requests"`
	Keys          int   `json:"keys"`
	UptimeSeconds int64 `json:"uptime_seconds"`
}

func main() {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConnsPerHost = numWorkers
	transport.MaxIdleConns = numWorkers

	client := &http.Client{
		Timeout:   10 * time.Second,
		Transport: transport,
	}

	var (
		wg        sync.WaitGroup
		succeeded atomic.Int64
		failed    atomic.Int64
	)

	totalPlanned := numWorkers * requestsPerWorker
	start := time.Now()

	for i := range numWorkers {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			for j := range requestsPerWorker {
				key := fmt.Sprintf("w%d-k%d", workerID, j)
				val := fmt.Sprintf("v%d-%d", workerID, j)

				if err := sendPair(client, key, val); err != nil {
					failed.Add(1)
					fmt.Fprintf(os.Stderr, "POST %s failed: %v\n", key, err)
					continue
				}
				succeeded.Add(1)
			}
		}(i)
	}

	wg.Wait()
	elapsed := time.Since(start)

	fmt.Printf("Done in %s\n", elapsed.Round(time.Millisecond))
	fmt.Printf("POST requests sent: %d (succeeded: %d, failed: %d)\n",
		totalPlanned, succeeded.Load(), failed.Load())

	stats, err := fetchStats(client)
	if err != nil {
		fmt.Fprintf(os.Stderr, "GET /stats failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Server /stats reports: requests=%d, keys=%d, uptime_seconds=%d\n",
		stats.Requests, stats.Keys, stats.UptimeSeconds)
}

func sendPair(client *http.Client, key, value string) error {
	body, err := json.Marshal(pairPayload{Key: key, Value: value})
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}

	resp, err := client.Post(baseURL+"/data", "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("http post: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if _, err := io.Copy(io.Discard, resp.Body); err != nil {
		return fmt.Errorf("drain body: %w", err)
	}

	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("unexpected status: %s", resp.Status)
	}

	return nil
}

func fetchStats(client *http.Client) (statsResponse, error) {
	var stats statsResponse

	resp, err := client.Get(baseURL + "/stats")
	if err != nil {
		return stats, fmt.Errorf("http get: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, resp.Body)
		return stats, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		return stats, fmt.Errorf("decode stats: %w", err)
	}

	return stats, nil
}
