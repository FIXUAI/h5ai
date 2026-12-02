//go:build !linux && !windows

package safefs

import (
	"errors"
	"io/fs"
	"os"
)

type nativeRoot struct{}

func newNative(string) (*nativeRoot, error) {
	return nil, errors.New("supported platforms: Linux and Windows")
}
func (*nativeRoot) close() error                  { return nil }
func (*nativeRoot) open(string) (*os.File, error) { return nil, ErrDenied }
func singleLink(*os.File, fs.FileInfo) bool       { return false }
