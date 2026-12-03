package app

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/la5nta/pat/internal/directories"
)

// HistoryEntry is a station and frequency that a connection has been established to.
type HistoryEntry struct {
	URL       string    `json:"url"` // Connect URL, without user info
	Target    string    `json:"target"`
	Transport string    `json:"transport"`
	Bandwidth string    `json:"bandwidth,omitempty"`
	Freq      string    `json:"freq,omitempty"` // Dial frequency in kHz, if known
	Locator   string    `json:"locator,omitempty"`
	Last      time.Time `json:"last"`
	Count     int       `json:"count"`
}

func (e HistoryEntry) sameAs(o HistoryEntry) bool {
	return e.Transport == o.Transport && e.Target == o.Target && e.Freq == o.Freq && e.Bandwidth == o.Bandwidth
}

type connectHistory struct {
	mu   sync.Mutex
	path string
}

func (a *App) history() *connectHistory {
	a.historyOnce.Do(func() {
		a.historyStore.path = filepath.Join(directories.StateDir(), ".connect-history_"+a.options.MyCall+".json")
	})
	return &a.historyStore
}

// ConnectHistory returns past connections, the most recent first.
func (a *App) ConnectHistory() ([]HistoryEntry, error) { return a.history().list() }

// RemoveConnectHistory forgets the entry with the given URL.
func (a *App) RemoveConnectHistory(url string) error { return a.history().remove(url) }

// ClearConnectHistory forgets all past connections.
func (a *App) ClearConnectHistory() error { return a.history().clear() }

// recordConnect remembers an established connection. freq is the radio's frequency, if known.
func (a *App) recordConnect(connectStr string, freq Frequency) {
	entry, ok := newHistoryEntry(connectStr, freq)
	if !ok {
		return
	}
	entry.Locator, entry.Last = a.config.Locator.String(), time.Now()
	if err := a.history().add(entry); err != nil {
		log.Printf("Unable to save connection history: %s", err)
	}
}

func newHistoryEntry(connectStr string, freq Frequency) (HistoryEntry, bool) {
	u, err := url.Parse(connectStr)
	// Telnet doesn't depend on location or radio, and its URL may carry a password.
	if err != nil || u.Scheme == "" || u.Scheme == MethodTelnet {
		return HistoryEntry{}, false
	}
	u.User = nil
	query := u.Query()
	if query.Get("freq") == "" && freq > 0 {
		query.Set("freq", strconv.FormatFloat(freq.KHz(), 'f', -1, 64))
		u.RawQuery = query.Encode()
	}
	return HistoryEntry{
		URL:       u.String(),
		Target:    strings.ToUpper(strings.TrimPrefix(u.Path, "/")),
		Transport: u.Scheme,
		Bandwidth: query.Get("bw"),
		Freq:      query.Get("freq"),
	}, true
}

func (h *connectHistory) list() ([]HistoryEntry, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.read()
}

func (h *connectHistory) add(entry HistoryEntry) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	entries, err := h.read()
	if err != nil {
		return err // Don't overwrite a file we can't read
	}
	entry.Count = 1
	if i := slices.IndexFunc(entries, entry.sameAs); i >= 0 {
		entry.Count += entries[i].Count
		entries = slices.Delete(entries, i, i+1)
	}
	return h.write(append([]HistoryEntry{entry}, entries...))
}

func (h *connectHistory) remove(url string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	entries, err := h.read()
	if err != nil {
		return err
	}
	return h.write(slices.DeleteFunc(entries, func(e HistoryEntry) bool { return e.URL == url }))
}

func (h *connectHistory) clear() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if err := os.Remove(h.path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

func (h *connectHistory) read() ([]HistoryEntry, error) {
	entries := []HistoryEntry{}
	b, err := os.ReadFile(h.path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return entries, nil
	case err != nil:
		return entries, err
	}
	if err := json.Unmarshal(b, &entries); err != nil {
		return []HistoryEntry{}, err
	}
	return entries, nil
}

// write replaces the file in one step, so an interrupted write can't lose the history.
func (h *connectHistory) write(entries []HistoryEntry) error {
	b, err := json.Marshal(entries)
	if err != nil {
		return err
	}
	tmp := h.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, h.path)
}
