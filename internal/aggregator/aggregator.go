package aggregator

import (
	"fmt"
	csvwriter "health_checker/internal/csv_writer"
	"health_checker/internal/model"
)

/**
One place responsible for:

metrics
logging
persistence

Workers only collect data.
*/

func Run(results <-chan model.Result, csvWriter *csvwriter.CSVWriter) {
	for result := range results {
		fmt.Printf(
			"[%s] %s | status=%d | latency=%dms | err=%s\n",
			result.TimeStamp.Format("2006-01-02 15:04:05"),
			result.URL,
			result.StatusCode,
			result.LatencyMS,
			result.Error,
		)
		csvWriter.Write(result)
	}
}
