package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const platformNote = "Add GoPlay to your Applications folder. Only your account will use this copy."

func installPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Applications", "GoPlay.app"), nil
}

func launchPlayer(dir string) *exec.Cmd { return exec.Command("/usr/bin/open", dir) }

// Use Apple's archiver to preserve signed bundle metadata and symlinks.
// The archive contains a single top-level GoPlay.app.
func extract(dir string, data payload, report func(float32)) error {
	parent := filepath.Dir(dir)
	archive := filepath.Join(parent, "player.zip")
	f, err := os.Create(archive)
	if err != nil {
		return err
	}
	defer os.Remove(archive)
	_, err = io.Copy(f, io.NewSectionReader(data, 0, data.size))
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	report(.4)
	if out, err := exec.Command("/usr/bin/ditto", "-x", "-k", archive, parent).CombinedOutput(); err != nil {
		return fmt.Errorf("unpacking GoPlay: %w (%s)", err, out)
	}
	report(.9)
	return managed(dir)
}

func managed(dir string) error {
	st, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !st.IsDir() {
		return fmt.Errorf("unexpected item at %s", dir)
	}
	info := filepath.Join(dir, "Contents", "Info.plist")
	id, err := exec.Command("/usr/bin/plutil", "-extract", "CFBundleIdentifier", "raw", "-o", "-", info).Output()
	if err != nil || strings.TrimSpace(string(id)) != "com.mehran9675.goplay" {
		return fmt.Errorf("could not verify the GoPlay bundle at %s", dir)
	}
	return nil
}

// Finder handles registration and macOS can replace a running bundle.
func replaceable(dir string) error { return managed(dir) }

func checkClosed(string) error { return nil }
func register(string) error    { return nil }
func unregister(string) error  { return nil }

func discardOld(dir string) error { return removeFiles(dir) }

// Preserve the previous app in the Trash, including any local additions.
func removeFiles(dir string) error {
	const trash = `ObjC.import("Foundation")
 function run(argv) {
   var error = Ref()
   var url = $.NSURL.fileURLWithPath(argv[0])
   if (!$.NSFileManager.defaultManager.trashItemAtURLResultingItemURLError(url, null, error))
     throw Error(ObjC.unwrap(error[0].localizedDescription))
 }`
	out, err := exec.Command("/usr/bin/osascript", "-l", "JavaScript", "-e", trash, dir).CombinedOutput()
	if err != nil {
		return fmt.Errorf("moving GoPlay to Trash: %w (%s)", err, out)
	}
	return nil
}
