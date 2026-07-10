package main

import (
	"errors"
	"strconv"
	"strings"
)

type logData struct {
	ip         string
	statusCode int
	latency    int
}

func (ld *logData) collectData(log string) error {
	// Format: [timestamp] LEVEL IP "METHOD PATH" STATUS LATENCYms

	// Extract IP: skip [timestamp] and LEVEL (3rd space-delimited token)
	i := strings.IndexByte(log, ' ')
	if i == -1 {
		return errors.New("log data: invalid format")
	}
	j := strings.IndexByte(log[i+1:], ' ')
	if j == -1 {
		return errors.New("log data: could not find ip")
	}
	ipStart := i + 1 + j + 1
	k := strings.IndexByte(log[ipStart:], ' ')
	if k == -1 {
		return errors.New("log data: could not find ip")
	}
	ld.ip = log[ipStart : ipStart+k]

	// Extract latency and status code from the end of the line:
	// ... STATUS LATENCYms
	lastSpace := strings.LastIndexByte(log, ' ')
	if lastSpace == -1 {
		return errors.New("log data: could not find latency")
	}
	latencyStr := strings.TrimSuffix(log[lastSpace+1:], "ms")
	var err error
	ld.latency, err = strconv.Atoi(latencyStr)
	if err != nil {
		return errors.New("log data: could not parse latency")
	}

	secondLastSpace := strings.LastIndexByte(log[:lastSpace], ' ')
	if secondLastSpace == -1 {
		return errors.New("log data: could not find status code")
	}
	ld.statusCode, err = strconv.Atoi(log[secondLastSpace+1 : lastSpace])
	if err != nil {
		return errors.New("log data: could not parse status code")
	}

	return nil
}

