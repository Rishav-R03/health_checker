package producer

import (
	"bufio"
	"health_checker/internal/model"
	"os"
)

// Read the file and return array of urls
func LoadURL(path string) ([]model.Job, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var jobs []model.Job
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		jobs = append(jobs, model.Job{
			URL: scanner.Text(),
		})
	}
	return jobs, scanner.Err()
}
