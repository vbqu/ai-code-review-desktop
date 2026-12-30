package main

import (
	"os"
	"path/filepath"
)

func install(source, dir, start string) error {
	data, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	for _, path := range []string{dir, start} {
		if err := os.MkdirAll(path, 0700); err != nil {
			return err
		}
	}
	tmp, err := os.CreateTemp(dir, "setup-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = os.Rename(tmp.Name(), filepath.Join(dir, "ForgeDesk.exe")); err != nil {
		return err
	}
	launcher := "@echo off\r\n\"%LOCALAPPDATA%\\Programs\\ForgeDesk\\ForgeDesk.exe\"\r\n"
	return os.WriteFile(filepath.Join(start, "ForgeDesk.cmd"), []byte(launcher), 0600)
}
