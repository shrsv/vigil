package main

import (
	"context"
	"errors"
	"log"
	"reflect"
	"time"

	"github.com/shrsv/vigil/internal/cloud"
)

// defaultServer is the address offered before the user chooses one.
const defaultServer = "https://vigil.cachedthoughts.workers.dev"

// syncEvery is how often changes made elsewhere are looked for.
const syncEvery = time.Minute

// syncLoop syncs every minute, and soon after being asked: at start, after
// signing in, after an edit and when a window opens.
func (v *Vigil) syncLoop() {
	var last time.Time // zero, so the first pass syncs
	tick := time.NewTicker(15 * time.Second)
	for {
		// Round(0) drops the monotonic reading, so time asleep counts.
		if now := time.Now().Round(0); now.Sub(last) >= syncEvery {
			last = now
			if err := v.SyncNow(); err != nil {
				log.Printf("sync: %v", err)
			}
		}
		select {
		case <-tick.C:
		case <-v.syncSoon:
			// Edits come in bursts, such as filling several slots.
			time.Sleep(time.Second)
			select {
			case <-v.syncSoon:
			default:
			}
			last = time.Time{}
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
	before, _ := v.store.Settings()
	changed, err := v.cloud.Sync(ctx)
	if changed {
		if after, err := v.store.Settings(); err == nil && !reflect.DeepEqual(after, before) {
			v.applySettings(after)
			v.app.Event.Emit("settings")
		}
		v.changed()
	}
	return err
}

// SignIn opens the browser and returns once sign-in finishes there.
func (v *Vigil) SignIn(server string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	err := v.signIn(ctx, server)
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

// DeleteData erases this computer's entries. The UI has the user type the word.
func (v *Vigil) DeleteData(confirm string) error {
	if confirm != "DELETE" {
		return errors.New("type DELETE to confirm")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	err := v.cloud.Erase(ctx)
	v.app.Event.Emit("erased") // the windows forget what they could undo
	v.changed()
	v.app.Event.Emit("sync")
	return err
}

// DeleteCloudData erases the server's copy. This computer keeps its entries.
func (v *Vigil) DeleteCloudData(confirm string) error {
	if confirm != "DELETE" {
		return errors.New("type DELETE to confirm")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	err := v.cloud.EraseServer(ctx)
	v.app.Event.Emit("sync")
	return err
}

// Members lists who may sign in to the server; only its admin gets a list.
func (v *Vigil) Members() (cloud.Members, error) { return v.changeMembers("", false) }

func (v *Vigil) Invite(email string) (cloud.Members, error) { return v.changeMembers(email, false) }

func (v *Vigil) RemoveMember(email string) (cloud.Members, error) {
	return v.changeMembers(email, true)
}

func (v *Vigil) changeMembers(email string, remove bool) (cloud.Members, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return v.cloud.Members(ctx, email, remove)
}
