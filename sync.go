package main

import (
	"context"
	"log"
	"time"

	"github.com/shrsv/vigil/internal/cloud"
)

// defaultServer is the address offered before the user chooses one.
const defaultServer = "https://vigil.cachedthoughts.workers.dev"

// syncLoop runs shortly after each local edit, and every few minutes to pick up
// edits made on other devices.
func (v *Vigil) syncLoop() {
	tick := time.NewTicker(2 * time.Minute)
	for {
		if err := v.SyncNow(); err != nil {
			log.Printf("sync: %v", err)
		}
		select {
		case <-tick.C:
		case <-v.syncSoon:
			time.Sleep(3 * time.Second) // let a burst of edits finish
		}
	}
}

func (v *Vigil) requestSync() {
	select {
	case v.syncSoon <- struct{}{}:
	default:
	}
}

func (v *Vigil) SyncStatus() (cloud.Status, error) { return v.cloud.Status() }

func (v *Vigil) SyncNow() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	changed, err := v.cloud.Sync(ctx)
	if changed {
		v.changed()
	}
	v.app.Event.Emit("sync")
	return err
}

// SignIn opens the browser and returns once sign-in finishes there.
func (v *Vigil) SignIn(server string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	err := v.cloud.SignIn(ctx, server, v.app.Browser.OpenURL)
	v.app.Event.Emit("sync")
	if err != nil {
		return err
	}
	v.showMain()
	v.requestSync()
	return nil
}

func (v *Vigil) SignOut() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err := v.cloud.SignOut(ctx)
	v.app.Event.Emit("sync")
	return err
}
