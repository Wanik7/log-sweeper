package main

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

type logData struct {
	ip         string
	statusCode int
	latency    int
}

var (
	ipRe      = regexp.MustCompile(`\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}`)
	statusRe  = regexp.MustCompile(`\s(\d{3})\s`)
	latencyRe = regexp.MustCompile(`\d+ms`)
)

func (ld *logData) collectData(log string) error {

	ip := ipRe.FindString(log)
	if ip == "" {
		return errors.New("log data: could not find ip")
	}

	statusCode := statusRe.FindString(log)
	if statusCode == "" {
		return errors.New("log data: could not find status code")
	}

	latencyStr := latencyRe.FindString(log)
	if latencyStr == "" {
		return errors.New("log data: could not find latency")
	}

	ld.ip = ip
	ld.statusCode, _ = strconv.Atoi(statusCode)
	ld.latency, _ = strconv.Atoi(strings.TrimSuffix(latencyStr, "ms"))

	return nil
}
