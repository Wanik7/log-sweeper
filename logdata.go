package main

import (
	"errors"
	"regexp"
	"strconv"
)

type logData struct {
	ip         string
	statusCode int
	latency    string
}

func (ld *logData) collectData(log string) error {
	re := regexp.MustCompile(`/d{1, 3}./d{1, 3}./d{1, 3}./d{1, 3}`)

	ip := re.FindString(log)
	if ip == "" {
		return errors.New("log data: could not find ip")
	}

	re = regexp.MustCompile(`/d{1, 3}`)

	statusCode := re.FindString(log)
	if statusCode == "" {
		return errors.New("log data: could not find status code")
	}

	re = regexp.MustCompile(`\d+ms`)

	latency := re.FindString(log)
	if latency == "" {
		return errors.New("log data: could not find latency")
	}

	ld.ip = ip
	ld.statusCode, _ = strconv.Atoi(statusCode)
	ld.latency = latency

	return nil
}
