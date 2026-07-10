package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
)

type sweeper struct {
	logs []logData
}

type stats struct {
	logCount      int
	errCount      int
	mostActiveIps []string
	slowestIps    []string
}

type ipCounter struct {
	ip    string
	count int
}

func (s *sweeper) parseLogs(filePath string) error {
	logFile, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("could not open log file: %v", err)
	}

	defer func() {
		if err = logFile.Close(); err != nil {
			err = fmt.Errorf("could not close log file: %v", err)
		}
	}()

	reader := bufio.NewReader(logFile)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			return fmt.Errorf("could not read line from log file: %v", err)
		}

		var data logData
		err = data.collectData(line)
		if err != nil {
			return fmt.Errorf("could not parse log line: %v", err)
		}
		s.logs = append(s.logs, data)
	}

	return nil
}

func (s *sweeper) collectStats() (stats, error) {
	countErrors := 0
	counter := 0
	freqMap := make(map[string]int)
	topSlowest := make([]logData, 0, 3)

	for _, log := range s.logs {
		counter++
		if log.statusCode >= 400 {
			countErrors++
		}

		if log.ip != "" {
			freqMap[log.ip]++
		}

		if len(topSlowest) < 3 {
			topSlowest = append(topSlowest, log)
			sort.Slice(topSlowest, func(i, j int) bool {
				return topSlowest[i].latency > topSlowest[j].latency
			})
		} else if log.latency > topSlowest[2].latency {
			topSlowest[2] = log
			sort.Slice(topSlowest, func(i, j int) bool {
				return topSlowest[i].latency > topSlowest[j].latency
			})
		}
	}

	counters := make([]ipCounter, 0, len(freqMap))
	for ip, count := range freqMap {
		counters = append(counters, ipCounter{ip: ip, count: count})
	}
	sort.Slice(counters, func(i, j int) bool {
		return counters[i].count > counters[j].count
	})

	mostActiveIps := make([]string, 0, len(counters))
	slowestIps := make([]string, 0, len(topSlowest))

	for _, item := range counters {
		mostActiveIps = append(mostActiveIps, item.ip)
	}

	for _, item := range topSlowest {
		slowestIps = append(mostActiveIps, item.ip)
	}

	return stats{
		logCount:      counter,
		errCount:      countErrors,
		mostActiveIps: mostActiveIps,
		slowestIps:    slowestIps,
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
