package app

import (
	"context"
	"slices"
	"testing"
)

func Test_runScan(t *testing.T) {
	run := func(results map[string]connectResult, abortAfter string) (tried []string, success bool) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		success = runScan(ctx, []string{"a", "b", "c"}, func(_ context.Context, _ int, target string) (connectResult, bool) {
			tried = append(tried, target)
			if target == abortAfter {
				cancel()
			}
			return results[target], results[target] == dialConnected
		})
		return tried, success
	}
	for _, tt := range []struct {
		name    string
		results map[string]connectResult
		abort   string
		tried   []string
		success bool
	}{
		{"all fail", nil, "", []string{"a", "b", "c"}, false},
		{"second connects", map[string]connectResult{"b": dialConnected}, "", []string{"a", "b"}, true},
		{"cancelled dial", map[string]connectResult{"a": dialCancelled}, "", []string{"a"}, false},
		{"abort between attempts", nil, "b", []string{"a", "b"}, false},
	} {
		if tried, success := run(tt.results, tt.abort); !slices.Equal(tried, tt.tried) || success != tt.success {
			t.Errorf("%s: tried %v success %v", tt.name, tried, success)
		}
	}
}
