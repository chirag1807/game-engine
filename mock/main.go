package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

const (
	totalUsers   = 1000
	workerCount  = 50
	apiURL       = "http://localhost:3000/submit"
	minDelayMs   = 10
	maxDelayMs   = 1000
)

type Payload struct {
	UserID   int    `json:"userId"`
	Response string `json:"response"`
}

func main() {
	rand.Seed(time.Now().UnixNano())

	jobs := make(chan int, totalUsers)
	var wg sync.WaitGroup

	// Start workers
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go worker(i, jobs, &wg)
	}

	// Send jobs
	for i := 1; i <= totalUsers; i++ {
		jobs <- i
	}
	close(jobs)

	wg.Wait()
	fmt.Println("All requests completed")


}

func worker(id int, jobs <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()

	client := &http.Client{}

	for userID := range jobs {

		// Random delay between 10ms to 1000ms
		delay := time.Duration(rand.Intn(maxDelayMs-minDelayMs+1)+minDelayMs) * time.Millisecond
		time.Sleep(delay)

		// Random response
		response := "no"
		if rand.Intn(2) == 1 {
			response = "yes"
		}

		payload := Payload{
			UserID:   userID,
			Response: response,
		}

		body, err := json.Marshal(payload)
		if err != nil {
			fmt.Println("JSON error:", err)
			continue
		}

		req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(body))
		if err != nil {
			fmt.Println("Request error:", err)
			continue
		}

		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			fmt.Println("API error:", err)
			continue
		}

		resp.Body.Close()

		fmt.Printf("Worker %d sent user %d -> %s\n", id, userID, response)
	}
}

func metrics() {

}
