package main

import (
	"fmt"
	"sync"
	// "http"
	"net/http"
	"time"
)

type HealthResult struct {
    URL          string
    StatusCode   int
    ResponseTime time.Duration
    Healthy      bool
    Error        error
}

type HealthSummary struct {
    Total        int
    Healthy      int
    Unhealthy    int
    AverageTime  time.Duration
}

var (
	client = &http.Client{
		Timeout: 3 * time.Second,
	}
)


func CheckHealth(url string) HealthResult {
	startTime := time.Now()
	res, err := client.Get(url)
	if err != nil {
		return HealthResult{
			URL: url,
			StatusCode: -1,
			Error: err,
			ResponseTime: time.Since(startTime),
		}
	}
	defer res.Body.Close()

    return HealthResult{
		URL: url,
		StatusCode: res.StatusCode,
		ResponseTime: time.Since(startTime),
		Healthy: res.StatusCode >= 200 && res.StatusCode < 300,
	}
}

func CheckHealthsV1(urls []string) ([]HealthResult, time.Duration) {
	var wg sync.WaitGroup
	start := time.Now()
	healthResults := make([]HealthResult, len(urls))


	for i, url := range urls {
        wg.Add(1)

		go func(idx int, targetUrl string) {
			defer wg.Done()
			healthResults[idx] = CheckHealth(targetUrl)
		}(i, url)
    }

	wg.Wait()
	return healthResults, time.Since(start)
}

func CheckHealthsV2(urls []string) ([]HealthResult, time.Duration) {
	var wg sync.WaitGroup
	start := time.Now()
	healthResults := make([]HealthResult, len(urls))
	resultsChan := make(chan HealthResult, len(urls))
	defer close(resultsChan)

	for _, url := range urls {
		wg.Add(1)
		go func(targetUrl string) {
			defer wg.Done()
			resultsChan <- CheckHealth(targetUrl)
		}(url)
	}
	for i := range len(urls){
		healthResults[i] = <-resultsChan
	}

	wg.Wait()

	return healthResults, time.Since(start)
}

func main() {
    urls := []string{
        "https://google.com",
        "https://github.com",
        "https://go.dev",
        "https://example.com",
        "https://httpbin.org/status/500",
        "https://invalid.invalid",
    }

    result, elapsed := CheckHealthsV1(urls)

    fmt.Println("Health results:")
    for _, res := range result {
		fmt.Printf("URL: %s, Status: %d, Time: %v, Healthy: %t\n", res.URL, res.StatusCode, res.ResponseTime, res.Healthy)
    }
	fmt.Println("Total time:", elapsed)
}