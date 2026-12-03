package app

import (
	"os"
	"path/filepath"
	"testing"
)

func Test_connectHistory(t *testing.T) {
	h := &connectHistory{path: filepath.Join(t.TempDir(), "history.json")}
	add := func(connectStr string, freq Frequency) {
		t.Helper()
		if e, ok := newHistoryEntry(connectStr, freq); ok {
			if err := h.add(e); err != nil {
				t.Fatal(err)
			}
		}
	}
	add("varahf://N0CALL:secret@/k7uni?bw=2750&freq=7100.5", 0)
	add("varahf:///K7UNI?freq=7100.5&bw=2750", 0) // Same again
	add("varahf:///NB7O", 14103500)               // Frequency from the radio
	add("ardop:///W1AW", 0)                       // Frequency unknown
	add("telnet://N0CALL:CMSTelnet@cms.winlink.org:8772/wl2k", 0)

	entries, err := (&connectHistory{path: h.path}).list() // From disk
	if err != nil || len(entries) != 3 {
		t.Fatalf("got %+v %v", entries, err)
	}
	if e := entries[2]; e.Target != "K7UNI" || e.Count != 2 || e.URL != "varahf:///K7UNI?freq=7100.5&bw=2750" {
		t.Errorf("repeat: %+v", e)
	}
	if e := entries[1]; e.Freq != "14103.5" || e.URL != "varahf:///NB7O?freq=14103.5" {
		t.Errorf("radio frequency: %+v", e)
	}
	if e := entries[0]; e.Freq != "" {
		t.Errorf("unknown frequency: %+v", e)
	}
	if err := h.remove(entries[1].URL); err != nil {
		t.Fatal(err)
	}
	if entries, _ = h.list(); len(entries) != 2 {
		t.Errorf("after remove: %+v", entries)
	}

	// A damaged file lists as empty, is left alone, and can be cleared.
	os.WriteFile(h.path, []byte("{broken"), 0o600)
	if entries, err := h.list(); err == nil || len(entries) != 0 {
		t.Errorf("damaged: %+v %v", entries, err)
	}
	e, _ := newHistoryEntry("ardop:///W1AW", 0)
	if h.add(e) == nil {
		t.Error("damaged file overwritten")
	}
	if err := h.clear(); err != nil {
		t.Fatal(err)
	}
	if entries, err := h.list(); err != nil || len(entries) != 0 {
		t.Errorf("after clear: %+v %v", entries, err)
	}
}
