//go:build !windows

package platform

import "errors"

// Logon tasks are a Windows feature.

func StartupTask() (exists, enabled bool) { return false, false }

func SetStartupTask(string) error { return errors.ErrUnsupported }

func RemoveStartupTask() error { return nil }

func RunEntryDisabled(string) bool { return false }
