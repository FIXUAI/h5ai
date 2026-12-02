//go:build linux

package safefs

import (
	"golang.org/x/sys/unix"
	"os"
	"path/filepath"
	"testing"
)

func TestRejectFIFOWithoutBlocking(t *testing.T) {
	r, dir := testRoot(t)
	if e := unix.Mkfifo(filepath.Join(dir, "pipe"), 0600); e != nil {
		t.Fatal(e)
	}
	if f, _, e := r.Open("/pipe"); e == nil {
		f.Close()
		t.Fatal("FIFO was served")
	}
}
func TestDescriptorStaysInsideRoot(t *testing.T) {
	r, dir := testRoot(t)
	outside := t.TempDir()
	os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("PRIVATE"), 0600)
	os.Mkdir(filepath.Join(dir, "slot"), 0700)
	os.WriteFile(filepath.Join(dir, "slot", "good.txt"), []byte("good"), 0600)
	if e := os.Rename(filepath.Join(dir, "slot"), filepath.Join(dir, "moved")); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(outside, filepath.Join(dir, "slot")); e != nil {
		t.Fatal(e)
	}
	if f, _, e := r.Open("/slot/secret.txt"); e == nil {
		f.Close()
		t.Fatal("replacement symlink was followed")
	}
	f, _, e := r.Open("/moved/good.txt")
	if e != nil {
		t.Fatal(e)
	}
	f.Close()
}
