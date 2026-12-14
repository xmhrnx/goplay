package library

import (
	"bytes"
	"io"
	"os"
)

// imageKind tells a DVD image from a Blu-ray one by the folder names in
// its file system, which lies at the start of the image. Without
// either, the size decides: a DVD holds at most 8.5 GB.
func imageKind(path string, size int64) DiscKind {
	f, err := os.Open(path)
	if err != nil {
		return NoDisc
	}
	defer f.Close() //nolint:errcheck // opened read-only: closing can't lose data
	// Only retain a small overlap for markers split across reads. A
	// Blu-ray marker takes precedence anywhere in the scan window.
	const overlap = len("VIDEO_TS") - 1
	r := io.LimitReader(f, 32<<20)
	buf := make([]byte, 64<<10)
	keep := 0
	dvd := false
	for {
		n, err := r.Read(buf[keep:])
		block := buf[:keep+n]
		if bytes.Contains(block, []byte("BDMV")) {
			return BluRay
		}
		dvd = dvd || bytes.Contains(block, []byte("VIDEO_TS"))
		if err != nil {
			break
		}
		keep = min(overlap, len(block))
		copy(buf, block[len(block)-keep:])
	}
	if !dvd && size > 8_600_000_000 {
		return BluRay
	}
	return DVD
}
