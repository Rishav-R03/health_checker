package main

import (
	"health_checker/internal/aggregator"
	csvwriter "health_checker/internal/csv_writer"
	"health_checker/internal/model"
	"health_checker/internal/producer"
	"health_checker/internal/worker"
	"log"
	"net/http"
	"sync"
	"time"
)

const (
	workercount = 8
	urlFilePath = "url.txt"
	output      = "output/result.csv"
)

func main() {
	log.Println("program started")
	startTime := time.Now()
	urls, err := producer.LoadURL(urlFilePath)
	if err != nil {
		log.Fatalf("Failed to load url: %v", err)
	}

	log.Printf("loaded %d urls", len(urls))

	jobs := make(chan model.Job, len(urls))         // made buffered to avoid program freezing
	results := make(chan model.Result, workercount) // made buffered

	// shared http client
	sharedClient := &http.Client{
		Timeout: 10 * time.Second,
	}

	csvWriter, err := csvwriter.NewCSVWriter(output)
	if err != nil {
		log.Fatalf("failed to create csv writer: %v \n", err)
	}
	defer csvWriter.Close()

	// aggregator

	var aggregatorwg sync.WaitGroup
	aggregatorwg.Add(1)

	go func() {
		defer aggregatorwg.Done()
		aggregator.Run(results, csvWriter)
	}()

	var workerWG sync.WaitGroup

	for i := 1; i <= workercount; i++ {
		workerWG.Add(1)
		go func(workerID int) {
			defer workerWG.Done()

			worker.StartWorker(workerID, sharedClient, jobs, results)
		}(i)
	}

	// feed jobs

	go func() {
		for _, job := range urls {
			jobs <- job
		}
		close(jobs)
	}()

	workerWG.Wait()
	close(results)
	aggregatorwg.Wait()

	log.Printf("All jobs completed successfully. Took %s", time.Since(startTime))
}
