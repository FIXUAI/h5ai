package safefs

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

var ErrDenied = errors.New("file access denied")

type Root struct {
	native *nativeRoot
	Path   string
}

func New(dir string) (*Root, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	abs, err = filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, err
	}
	if filepath.Dir(abs) == abs {
		return nil, errors.New("filesystem root cannot be shared")
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New("share root must be a directory")
	}
	native, err := newNative(abs)
	if err != nil {
		return nil, err
	}
	return &Root{native: native, Path: abs}, nil
}
func (r *Root) Close() error { return r.native.close() }

// Relative accepts a decoded URL path. It never decodes again or cleans away '..'.
func Relative(p string) (string, error) {
	if len(p) > 4096 || !utf8.ValidString(p) || !strings.HasPrefix(p, "/") || strings.Contains(p, "\\") {
		return "", ErrDenied
	}
	if p == "/" {
		return ".", nil
	}
	p = strings.TrimSuffix(strings.TrimPrefix(p, "/"), "/")
	parts := strings.Split(p, "/")
	for _, part := range parts {
		if !SafeName(part) {
			return "", ErrDenied
		}
	}
	switch strings.ToLower(parts[0]) {
	case "api", "admin", "assets", "healthz":
		return "", ErrDenied
	}
	return strings.Join(parts, "/"), nil
}

func SafeName(s string) bool {
	if !filepath.IsLocal(s) || s == "" || len(s) > 255 || !utf8.ValidString(s) || strings.HasPrefix(s, ".") || strings.HasPrefix(strings.ToLower(s), "_h5ai") || strings.HasSuffix(s, ".") || strings.HasSuffix(s, " ") {
		return false
	}
	// Percent-encoded-looking names are denied, so no later layer can decode them twice.
	for i, c := range s {
		if unicode.IsControl(c) || strings.ContainsRune("/\\:<>\"|?*", c) {
			return false
		}
		if c == '%' && i+2 < len(s) && isHex(s[i+1]) && isHex(s[i+2]) {
			return false
		}
	}
	base := strings.ToUpper(strings.SplitN(s, ".", 2)[0])
	for _, stem := range []string{"COM", "LPT"} {
		for _, digit := range []string{"¹", "²", "³"} {
			if base == stem+digit {
				return false
			}
		}
	}
	switch base {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return false
	}
	if len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) && base[3] >= '0' && base[3] <= '9' {
		return false
	}
	return true
}
func isHex(c byte) bool { return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F' }

func (r *Root) Open(p string) (*os.File, fs.FileInfo, error) {
	rel, err := Relative(p)
	if err != nil {
		return nil, nil, err
	}
	file, err := r.native.open(rel)
	if err != nil {
		return nil, nil, fs.ErrNotExist
	}
	info, err := file.Stat()
	if err != nil || (!info.IsDir() && !info.Mode().IsRegular()) || !singleLink(file, info) {
		file.Close()
		return nil, nil, ErrDenied
	}
	return file, info, nil
}
