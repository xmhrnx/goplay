// GoPlay Setup installs or removes the player for the current user.
package main

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"

	"github.com/xmhrnx/giode/v2"
)

//go:embed payload
var files embed.FS

//go:embed aurora.png
var artwork []byte

var version = "dev"

type setup struct {
	app                                                *giode.App
	dir                                                string
	archive                                            payload
	remove, busy, done                                 bool
	progress                                           float32
	problem                                            string
	background, primary, cancel, finish, launch, retry giode.Element
	minimize, dismiss                                  giode.Element
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	dir, err := installPath()
	if err != nil {
		return err
	}
	s := &setup{dir: dir}
	// embed.FS returns a read-only view of the executable's data. Open the
	// ZIP in place and stream each entry, even for large Windows DLLs.
	f, err := files.Open("payload/app.zip")
	if err == nil {
		defer f.Close()
		info, err := f.Stat()
		if err != nil {
			return err
		}
		s.archive = payload{f.(io.ReaderAt), info.Size()}
	} else if errors.Is(err, os.ErrNotExist) {
		s.remove = true
	} else {
		return err
	}
	if len(args) > 0 {
		switch {
		case len(args) == 1 && args[0] == "--install" && !s.remove:
			return install(s.dir, s.archive, func(float32) {})
		case len(args) == 1 && args[0] == "--uninstall":
			return uninstall(s.dir)
		default:
			return errors.New("usage: GoPlay Setup [--install | --uninstall]")
		}
	}
	bg, err := png.Decode(bytes.NewReader(artwork))
	if err != nil {
		return err
	}
	s.app = giode.New(giode.Config{
		Title: "GoPlay Setup", Size: image.Pt(660, 432), Center: true, Background: "#0c0d16",
		Frameless: true, Draggable: true,
		OnCloseRequest: func() bool { return !s.busy },
	})
	s.prepare(bg)
	return s.app.Run(s.view)
}

func (s *setup) start() {
	if s.busy || s.done {
		return
	}
	s.problem, s.busy, s.progress = "", true, 0
	go func() {
		var err error
		if s.remove {
			err = uninstall(s.dir)
		} else {
			err = install(s.dir, s.archive, func(f float32) { s.app.Post(func() { s.progress = f }) })
		}
		s.app.Post(func() {
			s.busy = false
			s.done = err == nil
			if err != nil {
				s.problem = err.Error()
			}
		})
	}()
}

func (s *setup) open() {
	cmd := launchPlayer(s.dir)
	if err := cmd.Start(); err != nil {
		s.problem = err.Error()
		return
	}
	s.app.Close()
}

func (s *setup) heading() string {
	switch {
	case s.problem != "" && s.done:
		return "Couldn’t open GoPlay"
	case s.problem != "":
		return "Setup paused"
	case s.done && s.remove:
		return "GoPlay removed"
	case s.done:
		return "Ready to play"
	case s.busy && s.remove:
		return "Removing GoPlay"
	case s.busy:
		return "Installing GoPlay"
	case s.remove:
		return "Remove GoPlay?"
	default:
		return "Install GoPlay"
	}
}

func (s *setup) detail() string {
	switch {
	case s.problem != "":
		return s.problem
	case s.remove:
		return "Your media, settings and watch history will stay on this computer."
	case s.done:
		return "GoPlay is installed for your account. Open it now or find it in your apps."
	case s.busy:
		return "Setting up your player and shortcuts…"
	default:
		return platformNote
	}
}

func (s *setup) actionLabel() string {
	if s.remove {
		return "Remove"
	}
	return "Install GoPlay"
}
func (s *setup) close() {
	if !s.busy {
		s.app.Close()
	}
}
