package worker

import (
	"context"
	"health_checker/internal/model"
	"net/http"
	"time"
)

/**
client := &http.Client{}
connection pooling
keep-alive
fewer TCP handshakes
lower latency
*/

func StartWorker(ctx context.Context, id int, client *http.Client, jobs <-chan model.Job, results chan<- model.Result) {
	for job := range jobs {
		start := time.Now()

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, job.URL, nil)
		if err != nil {
			results <- model.Result{
				URL:       job.URL,
				TimeStamp: time.Now(),
				Error:     err.Error(),
			}
			continue
		}
		req.Header.Set("User-Agent", "Go-Latency-Monitor/1.0")

		resp, err := client.Do(req)
		latency := time.Since(start)
		completedAt := time.Now()
		result := model.Result{
			URL:       job.URL,
			LatencyMS: latency.Milliseconds(),
			TimeStamp: completedAt,
		}
		if err != nil {
			result.Error = err.Error()
		} else {
			result.StatusCode = resp.StatusCode
			resp.Body.Close()
		}
		results <- result
	}
}
