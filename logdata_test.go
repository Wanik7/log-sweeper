package main

import (
	"testing"
)

func BenchmarkCollectData(b *testing.B) {
	log := `[2026-07-10T10:59:47] INFO 192.168.1.10 "GET /api/v1/data" 200 45ms`

	var data logData

	// b.ResetTimer()

	for b.Loop() {
		err := data.collectData(log)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func TestCollectData(t *testing.T) {
	tests := []struct {
		name        string
		log         string
		expected    logData
		expectError bool
	}{
		{
			name: "valid log",
			log:  "[2026-07-10T10:59:47] INFO 192.168.1.10 \"GET /api/v1/data\" 200 45ms",
			expected: logData{
				ip:         "192.168.1.10",
				statusCode: 200,
				latency:    45,
			},
			expectError: false,
		},
		{
			name: "valid log with error status",
			log:  "[2026-07-10T10:59:47] ERROR 10.0.0.1 \"POST /api/v1/submit\" 500 120ms",
			expected: logData{
				ip:         "10.0.0.1",
				statusCode: 500,
				latency:    120,
			},
			expectError: false,
		},
		{
			name: "valid log with long path",
			log:  "[2026-07-10T10:59:47] WARN 172.16.0.1 \"DELETE /api/v2/users/123/sessions\" 404 8ms",
			expected: logData{
				ip:         "172.16.0.1",
				statusCode: 404,
				latency:    8,
			},
			expectError: false,
		},
		{
			name:        "extra spaces breaks positional parsing",
			log:         "[2026-07-10T10:59:47] INFO  192.168.1.10   \"GET /api/v1/data\"  200   45ms",
			expectError: true,
		},
		{
			name:        "missing latency suffix",
			log:         "[2026-07-10T10:59:47] INFO 192.168.1.10 \"GET /api/v1/data\" 200 45",
			expected:    logData{ip: "192.168.1.10", statusCode: 200, latency: 45},
			expectError: false,
		},
		{
			name:        "non-numeric status code",
			log:         "[2026-07-10T10:59:47] INFO 192.168.1.10 \"GET /api/v1/data\" abc 45ms",
			expectError: true,
		},
		{
			name:        "non-numeric latency",
			log:         "[2026-07-10T10:59:47] INFO 192.168.1.10 \"GET /api/v1/data\" 200 slowms",
			expectError: true,
		},
		{
			name:        "empty string",
			log:         "",
			expectError: true,
		},
		{
			name:        "single word",
			log:         "hello",
			expectError: true,
		},
		{
			name:        "two words",
			log:         "hello world",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var data logData
			err := data.collectData(tt.log)
			if (err != nil) != tt.expectError {
				t.Errorf("collectData() error = %v, expectError %v", err, tt.expectError)
			}
			if !tt.expectError && data != tt.expected {
				t.Errorf("collectData() data = %v, expect %v", data, tt.expected)
			}
		})
	}
}
