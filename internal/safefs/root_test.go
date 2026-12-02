package safefs

import (
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestRelative(t *testing.T) {
	for _, p := range []string{"/../secret", "/a/../../secret", "//file", "/a//b", "/a\\b", "/a\x00b", "/.env", "/x/.git/config", "/_h5ai/private", "/CON.txt", "/COM1", "/a:stream", "/%2e%2e/x", "/foo%2Fbar", "/a/./b", "/a./b", "/api/secrets", "/ADMIN/"} {
		t.Run(p, func(t *testing.T) {
			if _, err := Relative(p); err == nil {
				t.Fatalf("accepted %q", p)
			}
		})
	}
	for _, p := range []string{"/", "/中文 文件.txt", "/dir/notes.md", "/100%.txt", "/hash#plus+.txt", "/file's & name.txt"} {
		if _, e := Relative(p); e != nil {
			t.Errorf("rejected %q: %v", p, e)
		}
	}
}
func testRoot(t *testing.T) (*Root, string) {
	t.Helper()
	dir := t.TempDir()
	root, e := New(dir)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { root.Close() })
	return root, dir
}
func TestOpenRegularAndHidden(t *testing.T) {
	r, dir := testRoot(t)
	os.WriteFile(filepath.Join(dir, "normal.txt"), []byte("good"), 0600)
	os.WriteFile(filepath.Join(dir, ".env"), []byte("secret"), 0600)
	f, _, e := r.Open("/normal.txt")
	if e != nil {
		t.Fatal(e)
	}
	b, _ := io.ReadAll(f)
	f.Close()
	if string(b) != "good" {
		t.Fatal(string(b))
	}
	for _, p := range []string{"/.env", "/../secret", "/normal.txt/child"} {
		if f, _, e := r.Open(p); e == nil {
			f.Close()
			t.Fatal("opened", p)
		}
	}
	d, info, e := r.Open("/")
	if e != nil || !info.IsDir() {
		t.Fatalf("root: %v", e)
	}
	defer d.Close()
	if _, e = d.ReadDir(-1); e != nil {
		t.Fatal(e)
	}
}
func TestRejectHardlinks(t *testing.T) {
	r, dir := testRoot(t)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("secret"), 0600)
	if e := os.Link(filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt")); e != nil {
		t.Skipf("hardlinks unavailable: %v", e)
	}
	for _, p := range []string{"/a.txt", "/b.txt"} {
		if f, _, e := r.Open(p); e == nil {
			f.Close()
			t.Fatal("hardlink was served", p)
		}
	}
}
func TestRejectSymlinks(t *testing.T) {
	r, dir := testRoot(t)
	outside := t.TempDir()
	os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("secret"), 0600)
	os.WriteFile(filepath.Join(dir, "good.txt"), []byte("good"), 0600)
	if e := os.Symlink(outside, filepath.Join(dir, "escape")); e != nil {
		t.Skipf("symlink privilege unavailable: %v", e)
	}
	os.Symlink("good.txt", filepath.Join(dir, "internal.txt"))
	for _, p := range []string{"/escape/secret.txt", "/internal.txt"} {
		if f, _, e := r.Open(p); e == nil {
			f.Close()
			t.Fatal("symlink was served", p)
		}
	}
}
func TestSymlinkSwapNeverLeaks(t *testing.T) {
	r, dir := testRoot(t)
	outside := t.TempDir()
	os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("PRIVATE"), 0600)
	probe := filepath.Join(dir, "probe")
	if e := os.Symlink(outside, probe); e != nil {
		t.Skipf("symlink privilege unavailable: %v", e)
	}
	os.Remove(probe)
	var wg sync.WaitGroup
	wg.Add(1)
	done := make(chan struct{})
	go func() {
		defer wg.Done()
		for {
			select {
			case <-done:
				return
			default:
			}
			os.Symlink(outside, probe)
			os.Remove(probe)
		}
	}()
	for i := 0; i < 500; i++ {
		f, _, e := r.Open("/probe/secret.txt")
		if e == nil {
			b, _ := io.ReadAll(f)
			f.Close()
			if len(b) > 0 {
				close(done)
				wg.Wait()
				t.Fatalf("read through symlink: %q", b)
			}
		}
	}
	close(done)
	wg.Wait()
}
func FuzzRelative(f *testing.F) {
	for _, s := range []string{"/", "/../secret", "/%2e%2e", "/中文/a.txt", "/a\\b", "//etc/passwd"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, p string) {
		rel, e := Relative(p)
		if e == nil {
			if rel == "" || filepath.IsAbs(rel) || !filepath.IsLocal(rel) {
				t.Fatalf("unsafe accepted path %q -> %q", p, rel)
			}
		}
	})
}
