package main

import (
	"testing"
	"time"
)

func TestParseDuration(t *testing.T) {
	tests := []struct {
		input   string
		want    time.Duration
		wantErr bool
	}{
		{input: "25", want: 25 * time.Minute},
		{input: "1.5", want: 90 * time.Second},
		{input: ".5", want: 30 * time.Second},
		{input: "0", want: 0},
		{input: "1h30", want: 90 * time.Minute},
		{input: "5s", want: 5 * time.Second},
		{input: "2m", want: 2 * time.Minute},
		{input: "1h", want: time.Hour},
		{input: "1h30m", want: 90 * time.Minute},
		{input: "", wantErr: true},
		{input: "abc", wantErr: true},
		{input: "5x", wantErr: true},
	}

	for _, tt := range tests {
		got, err := parseDuration(tt.input)
		if (err != nil) != tt.wantErr {
			t.Errorf("parseDuration(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			continue
		}
		if !tt.wantErr && got != tt.want {
			t.Errorf("parseDuration(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}
