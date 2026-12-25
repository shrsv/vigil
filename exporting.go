package main

import (
	"errors"
	"io"
	"os"
	"time"

	"github.com/shrsv/vigil/internal/export"
)

// Export saves every entry as "xlsx" (a sheet per day) or "zip" (a CSV per
// day) where the user chooses. It returns the path, or "" if cancelled.
func (v *Vigil) Export(format string) (string, error) {
	write, label := export.XLSX, "Excel workbook"
	switch format {
	case "xlsx":
	case "zip":
		write, label = export.CSVZip, "Zip of CSV files"
	default:
		return "", errors.New("unknown export format")
	}
	set, err := v.store.Settings()
	if err != nil {
		return "", err
	}
	entries, err := v.store.Range(time.Unix(0, 0), time.Now().AddDate(10, 0, 0))
	if err != nil {
		return "", err
	}
	days := export.Days(entries, set, time.Local)
	if len(days) == 0 {
		return "", errors.New("there are no entries to export yet")
	}
	path, err := v.app.Dialog.SaveFile().
		SetFilename("vigil-"+time.Now().Format(time.DateOnly)+"."+format).
		AddFilter(label, "*."+format).
		AttachToWindow(v.main).
		PromptForSingleSelection()
	if err != nil || path == "" {
		return "", err
	}
	return path, writeFile(path, func(w io.Writer) error { return write(w, days) })
}

// writeFile replaces path only once the whole file has been written.
func writeFile(path string, write func(io.Writer) error) error {
	temp := path + ".part"
	f, err := os.OpenFile(temp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	err = errors.Join(write(f), f.Close())
	if err == nil {
		err = os.Rename(temp, path)
	}
	if err != nil {
		os.Remove(temp)
	}
	return err
}
