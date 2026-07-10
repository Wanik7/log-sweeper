package main

import (
	"io"
	"log"
	"os"
)

func main() {
	s := &sweeper{}

	var reader io.Reader = os.Stdin
	if len(os.Args) > 1 {
		file, err := os.Open(os.Args[1])
		if err != nil {
			log.Fatalf("Error: could not open file: %v", err)
		}
		defer file.Close()
		reader = file
	}

	linesCh := make(chan string, 100)
	go func() {
		if err := s.parseLogs(reader, linesCh); err != nil {
			log.Printf("Error: could not read log %v", err)
		}
	}()
	resultStats, err := s.collectStats(linesCh)
	if err != nil {
		log.Fatalf("Error: could not collect stats %v", err)
	}

	if err := s.jsonReport(resultStats); err != nil {
		log.Fatalf("Error: could not write json report %v", err)
	}
}
