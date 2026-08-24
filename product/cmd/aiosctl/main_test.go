package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantOutput string
		wantError  string
	}{
		{
			name:       "version",
			args:       []string{"version"},
			wantCode:   0,
			wantOutput: "aiosctl dev",
		},
		{
			name:       "help",
			args:       []string{"help"},
			wantCode:   0,
			wantOutput: "Usage: aiosctl",
		},
		{
			name:      "unknown command",
			args:      []string{"missing"},
			wantCode:  2,
			wantError: `unknown command "missing"`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			code := run(test.args, &stdout, &stderr)
			if code != test.wantCode {
				t.Fatalf("run() code = %d, want %d", code, test.wantCode)
			}
			if !strings.Contains(stdout.String(), test.wantOutput) {
				t.Errorf("stdout = %q, want it to contain %q", stdout.String(), test.wantOutput)
			}
			if !strings.Contains(stderr.String(), test.wantError) {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), test.wantError)
			}
		})
	}
}
