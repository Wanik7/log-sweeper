package main

import (
	"bufio"
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
)

type sweeper struct{}

type stats struct {
	LogCount      int      `json:"log_count"`
	ErrCount      int      `json:"err_count"`
	MostActiveIps []string `json:"most_active_ips"`
	SlowestIps    []string `json:"slowest_ips"`
}

type ipCounter struct {
	ip    string
	count int
}

func (s *sweeper) parseLogs(reader io.Reader, logLinesCh chan<- string) error {
	defer close(logLinesCh)

	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		logLinesCh <- scanner.Text()
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error while reading logs: %v", err)
	}

	return nil
}

func (s *sweeper) collectStats(linesCh <-chan string) (stats, error) {
	countErrors := 0
	counter := 0
	freqMap := make(map[string]int)
	topSlowest := make([]logData, 0, 3)

	for line := range linesCh {
		var data logData
		if err := data.collectData(line); err != nil {
			continue
		}

		counter++
		if data.statusCode >= 400 {
			countErrors++
		}
		if data.ip != "" {
			freqMap[data.ip]++
		}

		if len(topSlowest) < 3 {
			topSlowest = append(topSlowest, data)
		} else if data.latency > topSlowest[2].latency {
			topSlowest[2] = data
		} else {
			continue
		}
		// Insertion sort for up to 3 elements (descending by latency)
		for n := len(topSlowest) - 1; n > 0 && topSlowest[n].latency > topSlowest[n-1].latency; n-- {
			topSlowest[n], topSlowest[n-1] = topSlowest[n-1], topSlowest[n]
		}
	}

	counters := make([]ipCounter, 0, len(freqMap))
	for ip, count := range freqMap {
		counters = append(counters, ipCounter{ip: ip, count: count})
	}
	slices.SortFunc(counters, func(a, b ipCounter) int {
		return cmp.Compare(b.count, a.count)
	})

	topActiveLimit := min(len(counters), 3)
	mostActiveIps := make([]string, 0, topActiveLimit)
	for i := range topActiveLimit {
		mostActiveIps = append(mostActiveIps, counters[i].ip)
	}

	slowestIps := make([]string, 0, len(topSlowest))
	for _, item := range topSlowest {
		slowestIps = append(slowestIps, item.ip)
	}

	return stats{
		LogCount:      counter,
		ErrCount:      countErrors,
		MostActiveIps: mostActiveIps,
		SlowestIps:    slowestIps,
	}, nil
}

func (s *sweeper) jsonReport(resultData stats) error {
	jsonFile, err := json.MarshalIndent(resultData, "", "  ")
	if err != nil {
		return fmt.Errorf("could not generate json report: %v", err)
	}

	err = os.WriteFile("report.json", jsonFile, 0644)
	if err != nil {
		return fmt.Errorf("could not write json file: %v", err)
	}

	return nil
}
