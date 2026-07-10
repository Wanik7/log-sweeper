package main

import (
	"reflect"
	"strings"
	"testing"
)

func BenchmarkParseLogs(b *testing.B) {
	input := strings.Repeat("[2026-07-10T10:59:47] INFO 192.168.1.10 \"GET /api/v1/data\" 200 45ms\n", 1000)
	var s sweeper

	b.ResetTimer()

	for b.Loop() {
		linesCh := make(chan string, 100)

		go func() {
			err := s.parseLogs(strings.NewReader(input), linesCh)
			if err != nil {
				b.Error(err)
			}
		}()

		for range linesCh {
		}
	}
}

func BenchmarkCollectStats(b *testing.B) {
	line := `[2026-07-10T10:59:47] INFO 192.168.1.10 "GET /api/v1/data" 200 45ms`
	numLines := 1000
	lines := make([]string, numLines)
	for i := 0; i < numLines; i++ {
		lines[i] = line
	}

	var s sweeper

	b.ResetTimer()
	for b.Loop() {
		b.StopTimer()
		linesCh := make(chan string, numLines)
		for _, l := range lines {
			linesCh <- l
		}
		close(linesCh)
		b.StartTimer()

		_, err := s.collectStats(linesCh)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func TestParseLogs(t *testing.T) {
	t.Run("reads all lines into channel", func(t *testing.T) {
		input := "[2026-07-10T10:59:47] INFO 192.168.1.10 \"GET /api\" 200 10ms\n" +
			"[2026-07-10T10:59:48] ERROR 10.0.0.1 \"POST /api\" 500 20ms\n" +
			"[2026-07-10T10:59:49] INFO 172.16.0.1 \"GET /health\" 200 5ms\n"

		var s sweeper
		linesCh := make(chan string, 10)

		err := s.parseLogs(strings.NewReader(input), linesCh)
		if err != nil {
			t.Fatalf("parseLogs() unexpected error: %v", err)
		}

		var lines []string
		for line := range linesCh {
			lines = append(lines, line)
		}

		if len(lines) != 3 {
			t.Errorf("expected 3 lines, got %d", len(lines))
		}
	})

	t.Run("empty input produces no lines", func(t *testing.T) {
		var s sweeper
		linesCh := make(chan string, 10)

		err := s.parseLogs(strings.NewReader(""), linesCh)
		if err != nil {
			t.Fatalf("parseLogs() unexpected error: %v", err)
		}

		var count int
		for range linesCh {
			count++
		}

		if count != 0 {
			t.Errorf("expected 0 lines, got %d", count)
		}
	})

	t.Run("channel is closed after completion", func(t *testing.T) {
		var s sweeper
		linesCh := make(chan string, 10)

		_ = s.parseLogs(strings.NewReader("one line\n"), linesCh)

		// Channel should be closed — a second range should complete immediately
		for range linesCh {
		}
		// If we get here, channel was properly closed
	})
}

func TestCollectStats(t *testing.T) {
	// Helper to create a pre-filled channel from a slice of strings
	makeCh := func(lines []string) <-chan string {
		ch := make(chan string, len(lines))
		for _, l := range lines {
			ch <- l
		}
		close(ch)
		return ch
	}

	t.Run("counts logs and errors", func(t *testing.T) {
		lines := []string{
			`[2026-07-10T10:59:47] INFO 192.168.1.10 "GET /api" 200 10ms`,
			`[2026-07-10T10:59:48] ERROR 192.168.1.10 "POST /api" 500 20ms`,
			`[2026-07-10T10:59:49] WARN 192.168.1.10 "GET /api" 404 15ms`,
		}

		var s sweeper
		result, err := s.collectStats(makeCh(lines))
		if err != nil {
			t.Fatalf("collectStats() unexpected error: %v", err)
		}

		if result.LogCount != 3 {
			t.Errorf("LogCount = %d, want 3", result.LogCount)
		}
		if result.ErrCount != 2 {
			t.Errorf("ErrCount = %d, want 2 (status 500 + 404)", result.ErrCount)
		}
	})

	t.Run("top 3 most active IPs", func(t *testing.T) {
		lines := []string{
			`[2026-07-10T11:00:00] INFO 10.0.0.1 "GET /a" 200 10ms`,
			`[2026-07-10T11:00:01] INFO 10.0.0.1 "GET /b" 200 10ms`,
			`[2026-07-10T11:00:02] INFO 10.0.0.1 "GET /c" 200 10ms`,
			`[2026-07-10T11:00:03] INFO 10.0.0.2 "GET /a" 200 10ms`,
			`[2026-07-10T11:00:04] INFO 10.0.0.2 "GET /b" 200 10ms`,
			`[2026-07-10T11:00:05] INFO 10.0.0.3 "GET /a" 200 10ms`,
			`[2026-07-10T11:00:06] INFO 10.0.0.4 "GET /a" 200 10ms`,
		}

		var s sweeper
		result, err := s.collectStats(makeCh(lines))
		if err != nil {
			t.Fatalf("collectStats() unexpected error: %v", err)
		}

		if len(result.MostActiveIps) != 3 {
			t.Fatalf("MostActiveIps length = %d, want 3", len(result.MostActiveIps))
		}

		expected := []string{"10.0.0.1", "10.0.0.2"}
		// First two positions are deterministic
		if !reflect.DeepEqual(result.MostActiveIps[:2], expected) {
			t.Errorf("MostActiveIps[:2] = %v, want %v", result.MostActiveIps[:2], expected)
		}
	})

	t.Run("top 3 slowest IPs sorted descending", func(t *testing.T) {
		lines := []string{
			`[2026-07-10T11:00:00] INFO 10.0.0.1 "GET /a" 200 100ms`,
			`[2026-07-10T11:00:01] INFO 10.0.0.2 "GET /a" 200 300ms`,
			`[2026-07-10T11:00:02] INFO 10.0.0.3 "GET /a" 200 200ms`,
			`[2026-07-10T11:00:03] INFO 10.0.0.4 "GET /a" 200 50ms`,
			`[2026-07-10T11:00:04] INFO 10.0.0.5 "GET /a" 200 500ms`,
		}

		var s sweeper
		result, err := s.collectStats(makeCh(lines))
		if err != nil {
			t.Fatalf("collectStats() unexpected error: %v", err)
		}

		expected := []string{"10.0.0.5", "10.0.0.2", "10.0.0.3"}
		if !reflect.DeepEqual(result.SlowestIps, expected) {
			t.Errorf("SlowestIps = %v, want %v", result.SlowestIps, expected)
		}
	})

	t.Run("fewer than 3 IPs", func(t *testing.T) {
		lines := []string{
			`[2026-07-10T11:00:00] INFO 10.0.0.1 "GET /a" 200 100ms`,
		}

		var s sweeper
		result, err := s.collectStats(makeCh(lines))
		if err != nil {
			t.Fatalf("collectStats() unexpected error: %v", err)
		}

		if result.LogCount != 1 {
			t.Errorf("LogCount = %d, want 1", result.LogCount)
		}
		if len(result.MostActiveIps) != 1 {
			t.Errorf("MostActiveIps length = %d, want 1", len(result.MostActiveIps))
		}
		if len(result.SlowestIps) != 1 {
			t.Errorf("SlowestIps length = %d, want 1", len(result.SlowestIps))
		}
	})

	t.Run("invalid lines are skipped", func(t *testing.T) {
		lines := []string{
			`[2026-07-10T11:00:00] INFO 10.0.0.1 "GET /a" 200 100ms`,
			`this is garbage`,
			`also invalid`,
			`[2026-07-10T11:00:01] INFO 10.0.0.2 "GET /a" 200 50ms`,
		}

		var s sweeper
		result, err := s.collectStats(makeCh(lines))
		if err != nil {
			t.Fatalf("collectStats() unexpected error: %v", err)
		}

		if result.LogCount != 2 {
			t.Errorf("LogCount = %d, want 2 (invalid lines should be skipped)", result.LogCount)
		}
	})

	t.Run("empty channel", func(t *testing.T) {
		var s sweeper
		result, err := s.collectStats(makeCh(nil))
		if err != nil {
			t.Fatalf("collectStats() unexpected error: %v", err)
		}

		if result.LogCount != 0 {
			t.Errorf("LogCount = %d, want 0", result.LogCount)
		}
		if result.ErrCount != 0 {
			t.Errorf("ErrCount = %d, want 0", result.ErrCount)
		}
	})
}

