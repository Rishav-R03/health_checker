package main

import (
	"context"
	"health_checker/internal/aggregator"
	csvwriter "health_checker/internal/csv_writer"
	"health_checker/internal/model"
	"health_checker/internal/producer"
	"health_checker/internal/worker"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

const (
	workerCount = 8
	urlFilePath = "url.txt"
	output      = "output/result.csv"
)

func main() {
	log.Println("program started")
	startTime := time.Now()

	// -------------------------------------------------------------------------
	// 1. Context & OS Signal Handling for Graceful Shutdown
	// -------------------------------------------------------------------------
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigChan)

	// Background listener that triggers cancellation if an OS signal is intercepted
	go func() {
		select {
		case sig := <-sigChan:
			log.Printf("received shutdown signal: %v. Initiating graceful stop...", sig)
			cancel()
		case <-ctx.Done():
			return
		}
	}()

	// -------------------------------------------------------------------------
	// 2. Resource Preparation (Data Loading & Clients)
	// -------------------------------------------------------------------------
	urls, err := producer.LoadURL(urlFilePath)
	if err != nil {
		log.Fatalf("Failed to load urls: %v", err)
	}
	log.Printf("loaded %d urls", len(urls))

	sharedClient := &http.Client{
		Timeout: 10 * time.Second,
	}

	csvWriter, err := csvwriter.NewCSVWriter(output)
	if err != nil {
		log.Fatalf("failed to create csv writer: %v \n", err)
	}
	defer csvWriter.Close()

	// -------------------------------------------------------------------------
	// 3. Channel Initialization (Buffered to minimize worker blockages)
	// -------------------------------------------------------------------------
	jobs := make(chan model.Job, workerCount)
	results := make(chan model.Result, workerCount)

	// -------------------------------------------------------------------------
	// 4. Concurrent Pipeline Execution (Aggregator, Workers, Feeder)
	// -------------------------------------------------------------------------

	// Start Aggregator: Reads results from the channel and logs them to CSV
	var aggregatorwg sync.WaitGroup
	aggregatorwg.Add(1)
	go func() {
		defer aggregatorwg.Done()
		aggregator.Run(results, csvWriter)
	}()

	// Start Workers: Pulls jobs, executes HTTP requests, pushes results
	var workerWG sync.WaitGroup
	for i := 1; i <= workerCount; i++ {
		workerWG.Add(1)
		go func(workerID int) {
			defer workerWG.Done()
			worker.StartWorker(ctx, workerID, sharedClient, jobs, results)
		}(i)
	}

	// Start Feeder: Context-aware loop feeding loaded URLs into the jobs queue
	go func() {
		defer close(jobs)
		for _, url := range urls {
			select {
			case <-ctx.Done():
				log.Println("job producer stopped early due to cancellation")
				return
			case jobs <- model.Job{URL: url.URL}:
			}
		}
	}()

	// -------------------------------------------------------------------------
	// 5. Orchestrated Teardown & Metrics
	// -------------------------------------------------------------------------

	// Wait for workers to finish processing and close the results channel
	workerWG.Wait()
	close(results)

	// Wait for the aggregator to finish flushing remaining results to the CSV
	aggregatorwg.Wait()

	// Print final tracking metrics based on exit state
	if ctx.Err() != nil {
		log.Printf("shutdown requested. runtime=%s", time.Since(startTime))
	} else {
		log.Printf("all jobs completed successfully. runtime=%s", time.Since(startTime))
	}
}
