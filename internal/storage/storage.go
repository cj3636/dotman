package storage

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// FileMeta holds inventory metadata.
type FileMeta struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// FileData data for upload.
type FileData struct {
	Path    string `json:"path"`
	Content []byte `json:"content"`
}

// Store manages file layout on disk.
type Store struct {
	BaseDir string
	mu      sync.Mutex // global coarse lock (can refine later)
}

func New(base string) *Store { return &Store{BaseDir: base} }

func (s *Store) ensure() error { return os.MkdirAll(filepath.Join(s.BaseDir, "hosts"), 0o755) }

// HostDir returns path to a host directory.
func (s *Store) HostDir(host string) string    { return filepath.Join(s.BaseDir, "hosts", host) }
func (s *Store) BackupsDir(host string) string { return filepath.Join(s.BaseDir, "backups", host) }

// UserBaseRelative returns user base relative path inside host.
func UserBaseRelative(user string) string {
	if user == "root" {
		return "root"
	}
	return filepath.Join("home", user)
}

// UserDir returns absolute path for a host+user base.
func (s *Store) UserDir(host, user string) string {
	return filepath.Join(s.HostDir(host), UserBaseRelative(user))
}

// PutFiles stores provided files (creates directories). Performs overwrite.
func (s *Store) PutFiles(host, user string, files []FileData) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.ensure(); err != nil {
		return err
	}
	base := s.UserDir(host, user)
	for _, f := range files {
		p := filepath.Clean(filepath.Join(base, f.Path))
		if !strings.HasPrefix(p, base) {
			return fmt.Errorf("invalid path traversal: %s", f.Path)
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, f.Content, 0o600); err != nil {
			return err
		}
	}
	return nil
}

// GetFile returns file content.
func (s *Store) GetFile(host, user, rel string) ([]byte, error) {
	p := filepath.Join(s.UserDir(host, user), rel)
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	return b, nil
}

// ListHosts returns host directory names.
func (s *Store) ListHosts() ([]string, error) {
	if err := s.ensure(); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(filepath.Join(s.BaseDir, "hosts"))
	if err != nil {
		return nil, err
	}
	hosts := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			hosts = append(hosts, e.Name())
		}
	}
	sort.Strings(hosts)
	return hosts, nil
}

// ListUsers returns discovered users for a host.
func (s *Store) ListUsers(host string) ([]string, error) {
	base := s.HostDir(host)
	users := []string{}
	if info, err := os.Stat(filepath.Join(base, "root")); err == nil && info.IsDir() {
		users = append(users, "root")
	}
	home := filepath.Join(base, "home")
	if _, err := os.Stat(home); errors.Is(err, os.ErrNotExist) {
		// no home directory yet; return any collected users (possibly just root)
		sort.Strings(users)
		return users, nil
	}
	_ = filepath.WalkDir(home, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if path == home {
			return nil
		}
		if d.IsDir() {
			rel, _ := filepath.Rel(home, path)
			if strings.Count(rel, string(os.PathSeparator)) == 0 { // direct children only as users
				users = append(users, rel)
				return filepath.SkipDir
			}
		}
		return nil
	})
	sort.Strings(users)
	return users, nil
}

// ListFiles returns metadata for all files under a host+user.
func (s *Store) ListFiles(host, user string) ([]FileMeta, error) {
	base := s.UserDir(host, user)
	var out []FileMeta
	err := filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(base, path)
		fi, err := d.Info()
		if err != nil {
			return nil
		}
		sha, _ := fileSHA256(path)
		out = append(out, FileMeta{Path: filepath.ToSlash(rel), Size: fi.Size(), SHA256: sha})
		return nil
	})
	if errors.Is(err, os.ErrNotExist) {
		return []FileMeta{}, nil
	}
	return out, err
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// DeletePath deletes file or directory inside host directory.
func (s *Store) DeletePath(host, rel string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := filepath.Clean(filepath.Join(s.HostDir(host), rel))
	if !strings.HasPrefix(p, s.HostDir(host)) {
		return fmt.Errorf("invalid path traversal")
	}
	return os.RemoveAll(p)
}

// PurgeHost removes entire host.
func (s *Store) PurgeHost(host string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return os.RemoveAll(s.HostDir(host))
}

// BackupHost creates a tar.gz backup of host directory. Always keeps at least 1.
func (s *Store) BackupHost(host string, maxKeep int) (string, error) {
	if maxKeep < 1 {
		maxKeep = 1
	}
	hostDir := s.HostDir(host)
	if _, err := os.Stat(hostDir); err != nil {
		return "", err
	}
	bdir := s.BackupsDir(host)
	if err := os.MkdirAll(bdir, 0o755); err != nil {
		return "", err
	}
	stamp := time.Now().Format("20060102-150405")
	name := fmt.Sprintf("%s.tar.gz", stamp)
	// ensure uniqueness (same second multiple backups)
	idx := 1
	for {
		if _, err := os.Stat(filepath.Join(bdir, name)); errors.Is(err, os.ErrNotExist) {
			break
		}
		name = fmt.Sprintf("%s-%d.tar.gz", stamp, idx)
		idx++
	}
	fpath := filepath.Join(bdir, name)
	f, err := os.Create(fpath)
	if err != nil {
		return "", err
	}
	gw := gzip.NewWriter(f)
	tw := tar.NewWriter(gw)
	err = filepath.Walk(hostDir, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(hostDir, path)
		if rel == "." {
			return nil
		}
		hdr, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		hdr.Name = filepath.ToSlash(rel)
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		if info.Mode().IsRegular() {
			fp, err := os.Open(path)
			if err != nil {
				return err
			}
			if _, err := io.Copy(tw, fp); err != nil {
				fp.Close()
				return err
			}
			fp.Close()
		}
		return nil
	})
	closeErr := tw.Close()
	if err == nil {
		err = closeErr
	}
	closeErr = gw.Close()
	if err == nil {
		err = closeErr
	}
	closeErr = f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(fpath)
		return "", err
	}
	// prune
	entries, _ := os.ReadDir(bdir)
	var backups []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".tar.gz") {
			backups = append(backups, e.Name())
		}
	}
	sort.Strings(backups)
	for len(backups) > maxKeep {
		old := backups[0]
		_ = os.Remove(filepath.Join(bdir, old))
		backups = backups[1:]
	}
	return name, nil
}

// ListBackups lists existing backup files for host (sorted newest last).
func (s *Store) ListBackups(host string) ([]string, error) {
	bdir := s.BackupsDir(host)
	entries, err := os.ReadDir(bdir)
	if err != nil {
		return []string{}, err
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".tar.gz") {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out, nil
}

// RestoreHost restores backup (creates pre-restore backup first if possible).
func (s *Store) RestoreHost(host, backupFile string, maxKeep int) error {
	bdir := s.BackupsDir(host)
	src := filepath.Join(bdir, backupFile)
	if _, err := os.Stat(src); err != nil {
		return err
	}
	// create pre-restore backup
	_, _ = s.BackupHost(host, maxKeep)
	// remove current host dir
	hostDir := s.HostDir(host)
	if err := os.RemoveAll(hostDir); err != nil {
		return err
	}
	if err := os.MkdirAll(hostDir, 0o755); err != nil {
		return err
	}
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	gr, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gr.Close()
	tr := tar.NewReader(gr)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		tgt := filepath.Join(hostDir, hdr.Name)
		if !strings.HasPrefix(tgt, hostDir) {
			return fmt.Errorf("invalid path in archive")
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(tgt, hdr.FileInfo().Mode()); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(tgt), 0o755); err != nil {
				return err
			}
			out, err := os.OpenFile(tgt, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, hdr.FileInfo().Mode())
			if err != nil {
				return err
			}
			if _, err := io.Copy(out, tr); err != nil {
				out.Close()
				return err
			}
			out.Close()
		}
	}
	return nil
}

// NormalizeNewlines converts CRLF and CR to LF for text content.
// It skips transformation if binary (heuristic: presence of NUL byte).
func NormalizeNewlines(b []byte) []byte {
	for _, c := range b {
		if c == 0 {
			return b
		}
	}
	// fast path: if no '\r' just return
	if !bytesContains(b, '\r') {
		return b
	}
	// replace CRLF then lone CR
	out := make([]byte, 0, len(b))
	for i := 0; i < len(b); i++ {
		if b[i] == '\r' {
			if i+1 < len(b) && b[i+1] == '\n' { // CRLF -> LF
				out = append(out, '\n')
				i++
				continue
			}
			out = append(out, '\n')
			continue
		}
		out = append(out, b[i])
	}
	return out
}

func bytesContains(b []byte, c byte) bool {
	for _, x := range b {
		if x == c {
			return true
		}
	}
	return false
}
