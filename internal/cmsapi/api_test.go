// Copyright 2023 Martin Hebnes Pedersen (LA5NTA). All rights reserved.
// Use of this source code is governed by the MIT-license that can be
// found in the LICENSE file.

package cmsapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestGetGatewayStatusEmbedded(t *testing.T) {
	// Get the embedded gateway status
	reader, err := getGatewayStatusEmbedded()
	if err != nil {
		t.Fatalf("Failed to get embedded gateway status: %v", err)
	}
	defer reader.Close()

	// Unmarshal into GatewayStatus struct
	var status GatewayStatus
	if err := json.NewDecoder(reader).Decode(&status); err != nil {
		t.Fatalf("Failed to unmarshal gateway status data: %v", err)
	}

	// Check that Gateways slice is not empty
	if len(status.Gateways) == 0 {
		t.Error("Gateway status contains empty Gateways slice")
	}

	// Test at least one gateway has valid data
	if len(status.Gateways) > 0 {
		gateway := status.Gateways[0]
		if gateway.Callsign == "" {
			t.Error("First gateway has empty Callsign")
		}
		if gateway.Latitude == 0 && gateway.Longitude == 0 {
			t.Error("First gateway has invalid coordinates (0,0)")
		}
	}
}

func TestGatewayStatusCustomURL(t *testing.T) {
	response := `{"Gateways":[{"Callsign":"N0CALL"}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		if r.Method != "POST" || r.URL.Path != "/gateway/status.json" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if r.Form.Get("extensions") != "1" {
			t.Error("extensions not requested from custom URL")
		}
		if r.Form.Has("key") {
			t.Error("Winlink access key sent to custom URL")
		}
		if got := r.Form["ServiceCodes"]; !slices.Equal(got, []string{"PUBLIC", "MERCURY"}) {
			t.Errorf("unexpected service codes: %v", got)
		}
		io.WriteString(w, response)
	}))
	defer srv.Close()

	cache := filepath.Join(t.TempDir(), "rmslist.json")
	download := func() error {
		f, err := GetGatewayStatusCached(context.Background(), srv.URL+"/gateway/status.json", cache, true, "PUBLIC", "MERCURY")
		if err == nil {
			f.Close()
		}
		return err
	}
	if err := download(); err != nil {
		t.Fatal(err)
	}
	// A bad response must not replace a good cache
	for _, bad := range []string{"<html></html>", "{}"} {
		response = bad
		if download() == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	// Without a cache, a failed download is an error, not the embedded Winlink list
	fresh := filepath.Join(t.TempDir(), "rmslist.json")
	if _, err := GetGatewayStatusCached(context.Background(), srv.URL+"/gateway/status.json", fresh, false, "PUBLIC", "MERCURY"); err == nil {
		t.Error("expected an error")
	}
	if _, err := os.Stat(fresh); err == nil {
		t.Error("cache written after a failed download")
	}
	if b, _ := os.ReadFile(cache); string(b) != `{"Gateways":[{"Callsign":"N0CALL"}]}` {
		t.Errorf("cache was modified: %q", b)
	}
}
