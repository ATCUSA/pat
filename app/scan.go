package app

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/la5nta/wl2k-go/transport"
)

// connectResult says how far a connection attempt got, which decides whether a scan goes on.
type connectResult int

const (
	dialFailed    connectResult = iota // No connection, another target may work
	dialCancelled                      // Aborted by the user
	dialConnected                      // A connection was established, even if the session then failed
)

// ConnectScan tries the connect strings in order until one establishes a connection, the list is
// used up or the user aborts. The error is set when the scan could not be started.
func (a *App) ConnectScan(targets []string) (success bool, err error) {
	if err := a.checkScanRigs(targets); err != nil {
		log.Println(err)
		return false, err
	}
	// Ask once up front, or a declined prompt would be repeated for every target.
	if !a.promptUnconfirmedAccount() {
		return false, errors.New("account not confirmed")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a.scanMu.Lock()
	if a.scanCancel != nil {
		a.scanMu.Unlock()
		return false, errors.New("a scan is already running")
	}
	a.scanCancel = cancel
	a.scanMu.Unlock()
	defer func() {
		a.setScanStatus("")
		a.scanMu.Lock()
		a.scanCancel = nil
		a.scanMu.Unlock()
		a.websocketHub.UpdateStatus()
	}()

	return runScan(ctx, targets, func(ctx context.Context, i int, target string) (connectResult, bool) {
		status := fmt.Sprintf("%d/%d", i+1, len(targets))
		log.Printf("Scan %s: %s", status, target)
		a.setScanStatus(status)
		a.websocketHub.UpdateStatus()
		return a.connect(ctx, target)
	}), nil
}

func runScan(ctx context.Context, targets []string, attempt func(context.Context, int, string) (connectResult, bool)) (success bool) {
	for i, target := range targets {
		if ctx.Err() != nil {
			break
		}
		if result, success := attempt(ctx, i, target); result != dialFailed {
			return success
		}
	}
	if ctx.Err() != nil {
		log.Println("Scan aborted")
	} else {
		log.Println("Scan finished without a connection")
	}
	return false
}

// checkScanRigs refuses a scan that has to change frequency without rig control, as every such
// attempt would fail.
func (a *App) checkScanRigs(targets []string) error {
	for _, target := range targets {
		if aliased, ok := a.config.ConnectAliases[target]; ok {
			target = aliased
		}
		url, err := transport.ParseURL(target)
		if err != nil || url.Params.Get("freq") == "" {
			continue // A bad entry fails on its own turn
		}
		if _, _, ok, err := a.VFOForTransport(url.Scheme); err != nil || !ok {
			return fmt.Errorf("a list with frequencies needs rig control, which is not set up for %s: add a hamlib rig and select it for that transport in the configuration", url.Scheme)
		}
	}
	return nil
}

// stopScan cancels a running scan, including the attempt in progress. It reports whether one was running.
func (a *App) stopScan() bool {
	a.scanMu.Lock()
	defer a.scanMu.Unlock()
	if a.scanCancel == nil {
		return false
	}
	a.scanCancel()
	return true
}

func (a *App) setScanStatus(s string) {
	a.scanMu.Lock()
	defer a.scanMu.Unlock()
	a.scanStatus = s
}

func (a *App) getScanStatus() string {
	a.scanMu.Lock()
	defer a.scanMu.Unlock()
	return a.scanStatus
}
