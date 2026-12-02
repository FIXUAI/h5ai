//go:build windows

package safefs

import (
	"golang.org/x/sys/windows"
	"io/fs"
	"os"
	"strings"
	"unsafe"
)

type nativeRoot struct{ handle windows.Handle }

func newNative(path string) (*nativeRoot, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(name, windows.FILE_GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, err
	}
	var data windows.ByHandleFileInformation
	if err = windows.GetFileInformationByHandle(h, &data); err != nil || data.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		windows.CloseHandle(h)
		return nil, ErrDenied
	}
	return &nativeRoot{handle: h}, nil
}
func (r *nativeRoot) close() error { return windows.CloseHandle(r.handle) }
func (r *nativeRoot) open(rel string) (*os.File, error) {
	parent := r.handle
	handles := []windows.Handle{}
	defer func() {
		for _, h := range handles {
			windows.CloseHandle(h)
		}
	}()
	parts := strings.Split(rel, "/")
	for i, part := range parts {
		if rel == "." {
			part = ""
		}
		name, err := windows.NewNTUnicodeString(part)
		if err != nil {
			return nil, err
		}
		attrs := windows.OBJECT_ATTRIBUTES{Length: uint32(unsafe.Sizeof(windows.OBJECT_ATTRIBUTES{})), RootDirectory: parent, ObjectName: name, Attributes: windows.OBJ_CASE_INSENSITIVE}
		var status windows.IO_STATUS_BLOCK
		var h windows.Handle
		options := uint32(windows.FILE_OPEN_REPARSE_POINT | windows.FILE_SYNCHRONOUS_IO_NONALERT)
		if i < len(parts)-1 || rel == "." {
			options |= windows.FILE_DIRECTORY_FILE
		}
		// Omitting FILE_SHARE_DELETE pins every ancestor while this traversal is active.
		err = windows.NtCreateFile(&h, windows.FILE_GENERIC_READ, &attrs, &status, nil, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, windows.FILE_OPEN, options, 0, 0)
		if err != nil {
			return nil, err
		}
		var data windows.ByHandleFileInformation
		if err = windows.GetFileInformationByHandle(h, &data); err != nil || data.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
			windows.CloseHandle(h)
			return nil, ErrDenied
		}
		if i == len(parts)-1 {
			return os.NewFile(uintptr(h), rel), nil
		}
		handles = append(handles, h)
		parent = h
	}
	return nil, ErrDenied
}
func singleLink(file *os.File, info fs.FileInfo) bool {
	if info == nil {
		return false
	}
	if info.IsDir() {
		return true
	}
	var data windows.ByHandleFileInformation
	return windows.GetFileInformationByHandle(windows.Handle(file.Fd()), &data) == nil && data.NumberOfLinks == 1
}
