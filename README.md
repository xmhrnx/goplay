# GoPlay

A video player for people who just want to watch something, with depth for
those who want to tune everything. It plays almost any file or stream with
mpv's engine, in an interface built with [Giode](https://github.com/xmhrnx/giode).

Made for macOS first, and built for Windows and Linux too.
Website: [xmhrnx.github.io/goplay](https://xmhrnx.github.io/goplay/).

## What it does

**Watching**
- Plays nearly every video and audio format, local or from a link: YouTube,
  Vimeo, Twitch and the thousands of other sites yt-dlp knows, and HLS/DASH
  streams.
- Hardware decoding on every platform (VideoToolbox, D3D11, VA-API), drawn
  straight from the GPU without copies.
- Resumes where you left off. Opening one episode queues the rest of the
  folder, in natural order (2 before 10).
- Recent files on the start screen, with how far you got.
- Drag and drop files, folders and subtitles, or paste a link or path.
- DVDs and Blu-rays: from a drive, a copied disc folder or an `.iso`
  image, starting at the movie, with the disc's other titles in Playback ›
  Titles. Disc menus aren't shown, and most Blu-rays sold are encrypted:
  they need libaacs and a key database.
- Media on your network: browse the videos and music shared by DLNA/UPnP
  media servers (a NAS, Plex, Emby, Jellyfin, Windows media sharing) and play
  a file or a whole folder. A server that isn't found by itself can be added
  by its address.

**Controls**
- The system's own window frame, in GoPlay's dark colors (on Windows 11 the
  title bar, its text and the border match the app).
- In a window, the controls sit below the picture, never over it.
  Fullscreen, they float over the video and appear when you move to the
  bottom edge; the pointer hides.
- Timeline with chapters, buffered ranges and an A–B loop, and a preview of
  the time and chapter under the pointer.
- Speed from 0.25× to 4× with pitch kept, frame stepping, A–B repeat, file
  and playlist repeat, shuffle, go to a time.
- Playlist and chapters panel; picture-in-picture in the screen's corner.
- Click to pause, double-click for fullscreen, wheel for volume (or seeking).
- A command palette (Ctrl+K, ⌘K on macOS) for every command, and every
  shortcut can be changed.
- In English and 26 other European languages: Bulgarian, Catalan, Croatian,
  Czech, Danish, Dutch, Estonian, Finnish, French, German, Greek, Hungarian,
  Italian, Latvian, Lithuanian, Norwegian, Polish, Portuguese, Romanian,
  Russian, Serbian, Slovak, Slovenian, Spanish, Swedish and Ukrainian. GoPlay
  follows the system's language, or the one picked in Settings › General.

**Picture and sound**
- Video, audio and subtitle tracks, a second subtitle line, external
  subtitle and audio files.
- Subtitle size, position, color, outline, background box, delay and text
  encoding; preferred audio and subtitle languages.
- Fit, fill or stretch; aspect ratio, zoom, rotation, mirroring;
  deinterlacing, debanding, smooth motion, color adjustments, display
  color profile.
- HDR10 and HLG video in HDR, on a display that has it on: on Windows,
  macOS, and Wayland compositors with the color management protocol (not
  X11). The window switches to an HDR surface while such a video plays,
  before its first frame. On macOS it's as bright as in other players.
  Everywhere else it's tone mapped to the display's brightness, by the
  file's values or each scene's own.
- Equalizer presets, loudness normalization, night mode (dynamic range
  compression), audio delay, output device, exclusive mode, surround
  passthrough.

**3D and VR**
- Stereoscopic 3D in side-by-side and top-and-bottom layouts (half or full,
  either eye first), shown as red/cyan, green/magenta or yellow/blue
  anaglyph, one eye in 2D, interleaved rows or columns for passive 3D
  monitors, checkerboard for 3D projectors, or side-by-side and
  top-and-bottom for 3D TVs.
- 360° and VR180 video (equirectangular, 180°, fisheye, YouTube's cubemap;
  mono or stereo): drag to look around, scroll to zoom.
- Recognizes 3D and 360° files by name ("3D.HSBS", "TAB", "360", "VR180").

**Casting**
- Chromecast, Google TV and Android TV, and DLNA/UPnP renderers (most smart
  TVs, consoles and receivers), found automatically on the network.
- Local files are served to the TV from GoPlay; files the TV can't play are
  repackaged (or converted) on the fly with FFmpeg. Subtitles are sent along.
- The controls drive the TV while casting; stopping picks up here where the
  TV left off.

**For power users**
- Every mpv option: in Settings, as "Extra mpv options", or in `mpv.conf`.
  `input.conf` bindings and mpv scripts (Lua or JavaScript) work too; keys
  GoPlay doesn't use reach them.
- `goplay --run=fullscreen,info movie.mkv` runs commands at startup.
- Media information panel (codec, resolution, color, bitrate, decoder,
  dropped frames) and the mpv log.

Settings, `mpv.conf`, `input.conf`, `scripts/` and resume data live in
GoPlay's folder: `~/Library/Application Support/goplay` on macOS,
`%AppData%\goplay` on Windows, `~/.config/goplay` on Linux (Settings ›
Advanced › Open Config Folder).

## Building

You need Go 1.26.6+, a C compiler, pkg-config, libmpv's development files and
the [giode CLI](https://github.com/xmhrnx/giode/tree/main/cli), which builds and
packages GoPlay from `giode.toml`:

```sh
go install github.com/xmhrnx/giode/v2/cli/cmd/giode@v2.0.38-alpha.1
giode run [file]       # build and run on this computer
giode build desktop    # this computer's packages, in dist/ (macOS: see below)
```

Build the standalone installers with Bash and `zip` on the target OS.
The script packages the native build with a custom Giode setup and removal
tool. Both tools run as the current user. Windows uses MSYS2.

```sh
giode build windows && scripts/build-setup.sh windows
giode build linux && scripts/build-setup.sh linux
giode build -arch arm64 dmg && scripts/build-setup.sh macos  # Finder DMG and setup app
giode build deb rpm       # Linux distribution packages
```

On Linux, install libmpv first, then run `chmod +x GoPlay-*-setup.run` and
launch the downloaded file. Setup installs to `~/.local/opt/goplay`.
Run `~/.local/opt/goplay/uninstall` to remove it. On Windows, use
**Settings → Apps → Installed apps**. Re-run setup to update. The flags
`--install` and `--uninstall` skip the confirmation screen. On macOS, drag
GoPlay to Applications in the mounted disk image, or unzip `-setup.zip`
and run GoPlay Setup to install in `~/Applications`. Move the app to the
Trash to remove it.

### macOS

```sh
xcode-select --install
brew install go mpv pkg-config
```

mpv needs libarchive, which Homebrew installs outside the folders
`pkg-config` looks in. Tell it where, in the terminal that builds GoPlay or in
`~/.zshrc`:

```sh
export PKG_CONFIG_PATH="$(for f in libarchive $(brew deps libarchive); do printf '%s:' "$(brew --prefix)/opt/$f/lib/pkgconfig"; done)$PKG_CONFIG_PATH"
```

Build with `-arch arm64` (`amd64` on an Intel Mac): the CLI builds for both
otherwise, and Homebrew's libmpv is for this Mac's processor alone.

```sh
giode build -arch arm64 macos
```

Move the app to Applications for Finder to offer it. To have files open in it
on a double click, select one, choose **File → Get Info**, pick GoPlay under
**Open with** and click **Change All**, once for each kind of file.

### Linux

```sh
# Debian and Ubuntu
sudo apt install build-essential pkg-config libmpv-dev zenity \
  libwayland-dev libx11-dev libx11-xcb-dev libxkbcommon-x11-dev libgles2-mesa-dev libegl1-mesa-dev \
  libffi-dev libxcursor-dev libvulkan-dev
```

### Windows

In an MSYS2 MINGW64 shell, install the compiler, pkg-config and ANGLE (or
have VS Code installed, whose ANGLE the CLI also finds), then put libmpv in
`build/native`, where `giode.toml` looks for it: extract
`mpv-dev-x86_64-*.7z` from shinchiro/mpv-winbuild-cmake's releases there and
describe it for pkg-config.

```sh
pacman -S mingw-w64-x86_64-gcc mingw-w64-x86_64-pkgconf mingw-w64-x86_64-angleproject
mkdir -p build/native   # extract mpv-dev-x86_64-*.7z here
printf 'prefix=%s\nName: mpv\nDescription: libmpv\nVersion: 0.40.0\nLibs: -L${prefix} -lmpv\nCflags: -I${prefix}/include\n' \
  "$(cygpath -m "$PWD/build/native")" > build/native/mpv.pc
export PKG_CONFIG_PATH="$PWD/build/native"
giode run
```

The CLI puts libmpv, ANGLE and the DLLs they need next to `GoPlay.exe`.

Optional at runtime: **yt-dlp** for web pages, **FFmpeg** for casting files
TVs can't play, and on Linux without a desktop portal **zenity** for folder
dialogs.

Publishing a release builds and tests it with the giode CLI on macOS (Apple
silicon), and on Linux and Windows for both x64 and ARM64, then attaches the
packages to it (`.github/workflows/build.yml`):

| | installer | portable |
|---|---|---|
| macOS | `.dmg` and `-setup.zip` with libmpv included | |
| Windows | `-setup.exe`, for the current user | `.zip`, libmpv and ANGLE next to `GoPlay.exe` |
| Linux | `-setup.run`, `.deb` and `.rpm`, using the system's libmpv | `.tar.gz` |

Each release also gets the Microsoft Store's `-appstore.msix` packages
(unsigned, for uploading there: Windows can't install them) and, with the
Apple secrets set, a signed and notarized `.dmg` and the Mac App Store's
`.pkg`. [RELEASING.md](RELEASING.md) covers the secrets and the stores.

GoPlay opens video and audio files from the file manager's "Open with", and
adds "Play with GoPlay" to its context menu: a Finder Quick Action on macOS
(once GoPlay is in Applications and has run once), an Explorer entry from the
Windows installer (under "Show more options" on Windows 11), and Dolphin,
Nemo, GNOME Files and Caja entries on Linux, added when GoPlay first runs.

## How it works

```
main.go                 command line, window icon
internal/mpv/           cgo binding: client API (commands, observed properties,
                        events, wakeups) and the OpenGL render API
internal/hdr/           converts mpv's HDR picture for the window's HDR surface
internal/player/        the mpv core GoPlay drives: state, commands, filters,
                        3D and 360° projection, track names
internal/app/           the player itself: the window and its frames, commands,
                        opening media, 3D/VR, casting, and the views
internal/app/components/ reusable Gox controls
internal/app/overlay/    messages and panels drawn over the video
internal/app/theme/      palette and dimensions
internal/app/typography/ platform fonts and on-demand script fallbacks
internal/actions/       the command registry: titles, shortcuts, the palette
internal/settings/      the settings table, its mpv mapping and the JSON store
internal/library/       recent files, folder scanning, natural sorting
internal/cast/          Chromecast (mDNS, Cast v2) and DLNA (SSDP, UPnP
                        AVTransport), and the HTTP server feeding them
```

**Rendering.** GoPlay is a `giode.App` with an underlay: each frame, libmpv
renders the video into the window's OpenGL framebuffer, then Gio draws the
Giode interface over it. Video stays on the GPU. On Windows the context is
OpenGL ES through ANGLE, so hardware-decoded D3D11 frames are shared without
copies; on macOS it's OpenGL, and on Linux OpenGL ES through EGL. The underlay
needs Giode's patched Gio, which `giode build` and `giode run` build against;
plain Go commands skip the `.gox` views. Use `giode fmt -w .` to format views
and `giode test -vet=all ./...` to compile and vet them with the Go packages.

**Efficiency.** Nothing runs unless something changed. A frame is drawn
when mpv has a new picture (its render callback), its events change what's
shown (its wakeup callback), the user does something, or a timer or animation
is due. Playback state comes from mpv's observed properties, not polling. A
paused or idle player uses no CPU, and during playback frames are drawn at
the video's rate. Playing a 1080p H.264 file on Windows uses about 2.7% of one
CPU core and 127 MB of private memory (70 MB idle), nearly all of it mpv,
FFmpeg and the graphics driver.

Decoding 4K on the CPU takes the most memory, about 35 MB per decoder thread
in 10-bit, so GoPlay uses at most 6 threads; `vd-lavc-threads` in `mpv.conf`
changes that. From 1440p up, colors are scaled by the graphics card's own
filter, which saves two textures of the video's size; `cscale` in `mpv.conf`
changes that. The fallback fonts for other scripts are parsed one by one, when
text needs them.

## Testing

Keep each view component in its own `.gox` file. Put event handlers and
styles on opening tags. Use `<visible>` for conditional layout and keep
state transitions in the matching Go files. The Giode CLI compiles
these files in a temporary overlay. Commit the source views and run
`giode fmt -check .` before submitting changes.

On Linux with software OpenGL, if playback advances but the picture stays
black, try `profile=fast` in a temporary GoPlay `mpv.conf`. This reduces
the rendering work and changes scaling quality. For headless tests without
an audio device, add `ao=null` to that temporary configuration.

Generate the test fixtures and run the full suite with the following commands.

```sh
scripts/test-media.sh /tmp/media      # small test videos, made with FFmpeg
GOPLAY_TEST_MEDIA=/tmp/media/chapters.mkv GOPLAY_TEST_MEDIA_DIR=/tmp/media giode test -vet=all ./...
```

Without those variables, the tests that need real media and libmpv are
skipped.
