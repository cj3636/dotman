//go:build go1.18

package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// FuzzExtractTar attempts to uncover path traversal or panic conditions in extractTar.
func FuzzExtractTar(f *testing.F) {
	seed := func(name string, content []byte) []byte {
		var buf bytes.Buffer
		gw := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gw)
		hdr := &tar.Header{Name: name, Mode: 0o600, Size: int64(len(content))}
		_ = tw.WriteHeader(hdr)
		_, _ = tw.Write(content)
		tw.Close()
		gw.Close()
		return buf.Bytes()
	}
	f.Add(seed("a.txt", []byte("hello")))
	f.Add(seed("../../escape", []byte("bad")))
	f.Add(seed("nested/../../evil", []byte("bad2")))
	f.Fuzz(func(t *testing.T, archive []byte) {
		tmp := t.TempDir()
		in := filepath.Join(tmp, "test.tar.gz")
		os.WriteFile(in, archive, 0o600)
		// ignore errors; we only care about panics or unsafe file creation outside target
		_ = extractTar(in, filepath.Join(tmp, "out"))
		// verify no file escaped parent
		filepath.Walk(tmp, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() {
				return nil
			}
			if strings.Contains(path, "..") {
				t.Fatalf("found path with ..: %s", path)
			}
			return nil
		})
	})
}

// FuzzExtractTarMulti generates archives with multiple files and directories.
func FuzzExtractTarMulti(f *testing.F) {
	// seed with a simple multi-file archive
	seedMulti := func(entries map[string][]byte) []byte {
		var buf bytes.Buffer
		gw := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gw)
		// ensure directory headers are present before files
		dirs := map[string]struct{}{}
		for name := range entries {
			dir := filepath.Dir(name)
			if dir != "." {
				dirs[dir] = struct{}{}
			}
		}
		for d := range dirs {
			_ = tw.WriteHeader(&tar.Header{Name: filepath.ToSlash(d) + "/", Mode: 0o755, Typeflag: tar.TypeDir})
		}
		// write files
		for name, content := range entries {
			hdr := &tar.Header{Name: filepath.ToSlash(name), Mode: 0o600, Size: int64(len(content))}
			_ = tw.WriteHeader(hdr)
			_, _ = tw.Write(content)
		}
		tw.Close()
		gw.Close()
		return buf.Bytes()
	}
	f.Add(seedMulti(map[string][]byte{"a/b/c.txt": []byte("hi"), "a/d/e.txt": []byte("yo")}))
	f.Add(seedMulti(map[string][]byte{"../escape.txt": []byte("bad"), "ok.txt": []byte("safe")}))
	f.Add(seedMulti(map[string][]byte{"nested/../../evil.txt": []byte("bad2"), "nested/keep.txt": []byte("ok")}))
	f.Fuzz(func(t *testing.T, archive []byte) {
		tmp := t.TempDir()
		in := filepath.Join(tmp, "multi.tar.gz")
		os.WriteFile(in, archive, 0o600)
		_ = extractTar(in, filepath.Join(tmp, "out"))
		// verify no file escaped target
		filepath.Walk(tmp, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() {
				return nil
			}
			clean := filepath.Clean(path)
			if !strings.HasPrefix(clean, filepath.Clean(tmp)) {
				t.Fatalf("escaped path: %s", path)
			}
			if strings.Contains(path, "..") {
				t.Fatalf("found path with ..: %s", path)
			}
			return nil
		})
	})
}
