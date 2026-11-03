package main

import "testing"

func TestTelemetryDisabled(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want bool
	}{
		{"unset", nil, false},
		{"EOS_NO_TELEMETRY=1", map[string]string{"EOS_NO_TELEMETRY": "1"}, true},
		{"EOS_NO_TELEMETRY=true", map[string]string{"EOS_NO_TELEMETRY": "true"}, true},
		{"EOS_NO_TELEMETRY=0", map[string]string{"EOS_NO_TELEMETRY": "0"}, false},
		{"EOS_NO_TELEMETRY=false", map[string]string{"EOS_NO_TELEMETRY": "false"}, false},
		{"EOS_NO_TELEMETRY=FALSE", map[string]string{"EOS_NO_TELEMETRY": "FALSE"}, false},
		{"EOS_NO_TELEMETRY empty", map[string]string{"EOS_NO_TELEMETRY": ""}, false},
		{"DO_NOT_TRACK=1", map[string]string{"DO_NOT_TRACK": "1"}, true},
		{"DO_NOT_TRACK=0", map[string]string{"DO_NOT_TRACK": "0"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := telemetryDisabled(func(k string) string { return tt.env[k] })
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
