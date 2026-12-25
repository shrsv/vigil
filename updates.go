package main

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/endpoint"
)

const (
	releases = "https://github.com/shrsv/vigil/releases"
	// relaunchKey notes that an unattended update should come back in the tray.
	relaunchKey = "relaunchHidden"
)

// selfUpdate is set to "off" with -ldflags "-X main.selfUpdate=off" in a build
// made to run local changes, which the next release would replace.
var selfUpdate = "on"

// autoUpdate downloads new releases and installs them when no window is open,
// so updating never interrupts typing. Pre-release builds follow the beta
// manifest.
func (v *Vigil) autoUpdate(publicKey []byte) {
	if selfUpdate == "off" {
		return
	}
	url := releases + "/latest/download/manifest.json"
	if strings.Contains(version, "-") {
		url = releases + "/download/beta/manifest.json"
	}
	provider, err := endpoint.New(endpoint.Config{URL: url})
	if err == nil {
		err = v.app.Updater.Init(updater.Config{
			CurrentVersion: version,
			Providers:      []updater.Provider{provider},
			PublicKey:      publicKey,
		})
	}
	if err != nil {
		log.Printf("updater: %v", err)
		return
	}
	v.mu.Lock()
	v.updatesOn = true
	v.mu.Unlock()

	next := time.Now()
	for ; ; time.Sleep(time.Minute) {
		if v.Status().UpdateReady == "" {
			if time.Now().Before(next) {
				continue
			}
			next = time.Now().Add(time.Hour)
			if _, err := v.CheckForUpdate(); err != nil {
				log.Printf("update: %v", err)
			}
			continue
		}
		set, err := v.store.Settings()
		if err == nil && set.AutoUpdate && !v.main.IsVisible() && !v.quick.IsVisible() {
			if err := v.store.Put(relaunchKey, true); err != nil {
				log.Printf("update: %v", err)
				continue
			}
			if err := v.RestartToUpdate(); err != nil {
				log.Printf("update restart: %v", err)
				_ = v.store.Put(relaunchKey, false)
				time.Sleep(time.Hour)
			}
		}
	}
}

// CheckForUpdate downloads a newer release if there is one and returns its
// version, or "" when this is the latest.
func (v *Vigil) CheckForUpdate() (string, error) {
	v.updating.Lock()
	defer v.updating.Unlock()
	v.mu.Lock()
	on, ready := v.updatesOn, v.updateReady
	v.mu.Unlock()
	if !on {
		return "", errors.New("updates are not available in this build")
	}
	if ready != "" {
		return ready, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	release, err := v.app.Updater.Check(ctx)
	if err != nil || release == nil {
		return "", err
	}
	if err := v.app.Updater.DownloadAndInstall(ctx); err != nil {
		return "", err
	}
	v.mu.Lock()
	v.updateReady = release.Version
	v.mu.Unlock()
	v.app.Event.Emit("changed")
	return release.Version, nil
}

// RestartToUpdate applies a downloaded update.
func (v *Vigil) RestartToUpdate() error {
	return v.app.Updater.Restart(context.Background())
}

// relaunchedByUpdate reports, once, that an unattended update restarted us.
func (v *Vigil) relaunchedByUpdate() bool {
	var yes bool
	if err := v.store.Get(relaunchKey, &yes); err != nil || !yes {
		return false
	}
	if err := v.store.Put(relaunchKey, false); err != nil {
		log.Printf("update: %v", err)
	}
	return true
}
