//go:build linux

package safefs

import (
	"fmt"
	"golang.org/x/sys/unix"
	"io/fs"
	"os"
)

type nativeRoot struct{ fd int }

func newNative(path string) (*nativeRoot, error) {
	fd, err := unix.Open(path, unix.O_PATH|unix.O_DIRECTORY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	r := &nativeRoot{fd: fd}
	f, err := r.open(".")
	if err != nil {
		unix.Close(fd)
		return nil, fmt.Errorf("openat2 with strict path resolution is required (check kernel/seccomp): %w", err)
	}
	f.Close()
	return r, nil
}
func (r *nativeRoot) close() error { return unix.Close(r.fd) }
func (r *nativeRoot) open(rel string) (*os.File, error) {
	fd, err := unix.Openat2(r.fd, rel, &unix.OpenHow{
		Flags:   uint64(unix.O_RDONLY | unix.O_NONBLOCK | unix.O_CLOEXEC),
		Resolve: uint64(unix.RESOLVE_BENEATH | unix.RESOLVE_NO_SYMLINKS | unix.RESOLVE_NO_MAGICLINKS | unix.RESOLVE_NO_XDEV),
	})
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(fd), rel), nil
}
func singleLink(file *os.File, info fs.FileInfo) bool {
	if info == nil {
		return false
	}
	if info.IsDir() {
		return true
	}
	var st unix.Stat_t
	return unix.Fstat(int(file.Fd()), &st) == nil && st.Nlink == 1
}
