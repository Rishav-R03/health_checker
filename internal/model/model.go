package model

import "time"

type Job struct {
	URL string
}

type Result struct {
	URL        string
	StatusCode int
	LatencyMS  int64
	TimeStamp  time.Time
	Error      string
}
