package main

import (
	"os"
	"sync"

	"github.com/shrsv/vigil/internal/cloud"
	"github.com/shrsv/vigil/internal/platform"
	"github.com/shrsv/vigil/internal/store"
)

// openCore opens the database and the sync client once per process. On a phone
// the app and the background handlers share them.
var openCore = func() func() (*store.Store, *cloud.Client, error) {
	var (
		once   sync.Once
		db     *store.Store
		client *cloud.Client
		err    error
	)
	return func() (*store.Store, *cloud.Client, error) {
		once.Do(func() {
			if db, err = openStore(); err != nil {
				return
			}
			host, _ := os.Hostname()
			client = &cloud.Client{Store: db, Secrets: platform.Secrets{}, DefaultServer: defaultServer, Device: host}
		})
		return db, client, err
	}
}()
