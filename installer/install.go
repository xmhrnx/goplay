package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type payload struct {
	io.ReaderAt
	size int64
}

func install(dir string, archive payload, report func(float32)) error {
	parent := filepath.Dir(dir)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return err
	}
	work, err := os.MkdirTemp(parent, ".goplay-setup-")
	if err != nil {
		return err
	}
	fresh, old := filepath.Join(work, filepath.Base(dir)), filepath.Join(work, "previous-"+filepath.Base(dir))
	defer os.Remove(work) // preserve a backup if restoring it fails
	if err = os.Mkdir(fresh, 0700); err != nil {
		return err
	}
	defer os.RemoveAll(fresh)
	if err = extract(fresh, archive, report); err != nil {
		return err
	}
	_, err = os.Lstat(dir)
	update := err == nil
	if update {
		if err = replaceable(dir); err != nil {
			return err
		}
		if err = checkClosed(dir); err != nil {
			return err
		}
		if err = os.Rename(dir, old); err != nil {
			return fmt.Errorf("close GoPlay before updating: %w", err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err = os.Rename(fresh, dir); err == nil {
		if err = register(dir); err == nil {
			report(1)
			if update {
				return discardOld(old)
			}
			return nil
		}
		if moveErr := os.Rename(dir, fresh); moveErr != nil {
			return errors.Join(err, moveErr)
		}
	}
	if update {
		if restoreErr := os.Rename(old, dir); restoreErr != nil {
			return errors.Join(err, restoreErr)
		}
		return errors.Join(err, register(dir))
	}
	return err
}

func uninstall(dir string) error {
	if err := managed(dir); err != nil {
		return err
	}
	if err := checkClosed(dir); err != nil {
		return err
	}
	if err := unregister(dir); err != nil {
		return err
	}
	return removeFiles(dir)
}
