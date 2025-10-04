package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"DotMan/internal/console"
	"DotMan/internal/storage"
)

// collectLocal builds FileMeta list for compare
func collectLocal(dir string) []storage.FileMeta {
	var out []storage.FileMeta
	dir = filepath.Clean(dir)
	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		sha, _ := fileHash(path)
		out = append(out, storage.FileMeta{Path: filepath.ToSlash(rel), Size: info.Size(), SHA256: sha})
		return nil
	})
	return out
}

// gatherUpload scans files in dir, computes SHA256, prepares for upload
func gatherUpload(dir string) []storage.FileData {
	var out []storage.FileData
	dir = filepath.Clean(dir)
	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		b, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		out = append(out, storage.FileData{Path: filepath.ToSlash(rel), Content: b})
		return nil
	})
	return out
}

// collectLocalPatterns scans only the files/dirs in patterns, with progress output
func collectLocalPatterns(dir string, patterns []string) []storage.FileMeta {
	var out []storage.FileMeta
	dir = filepath.Clean(dir)
	var totalFiles int
	var totalSize int64
	for _, pat := range patterns {
		fullPath := filepath.Join(dir, pat)
		info, err := os.Lstat(fullPath)
		if err != nil {
			console.PrintWarn(fmt.Sprintf("Pattern not found: %s", pat))
			continue
		}
		if info.IsDir() {
			filepath.Walk(fullPath, func(path string, info os.FileInfo, err error) error {
				if err != nil || info.IsDir() {
					return nil
				}
				rel, _ := filepath.Rel(dir, path)
				sha, _ := fileHash(path)
				out = append(out, storage.FileMeta{Path: filepath.ToSlash(rel), Size: info.Size(), SHA256: sha})
				totalFiles++
				totalSize += info.Size()
				console.PrintInfo(fmt.Sprintf("Scanning: %s (%d bytes)", rel, info.Size()))
				console.PrintInfo(fmt.Sprintf("Running total: %d files, %d bytes", totalFiles, totalSize))
				return nil
			})
		} else {
			rel, _ := filepath.Rel(dir, fullPath)
			sha, _ := fileHash(fullPath)
			out = append(out, storage.FileMeta{Path: filepath.ToSlash(rel), Size: info.Size(), SHA256: sha})
			totalFiles++
			totalSize += info.Size()
			console.PrintInfo(fmt.Sprintf("Scanning: %s (%d bytes)", rel, info.Size()))
			console.PrintInfo(fmt.Sprintf("Running total: %d files, %d bytes", totalFiles, totalSize))
		}
	}
	return out
}

// gatherUploadPatterns scans only the files/dirs in patterns, with progress output
func gatherUploadPatterns(dir string, patterns []string) []storage.FileData {
	var out []storage.FileData
	dir = filepath.Clean(dir)
	var totalFiles int
	var totalSize int64
	for _, pat := range patterns {
		fullPath := filepath.Join(dir, pat)
		info, err := os.Lstat(fullPath)
		if err != nil {
			continue
		}
		if info.IsDir() {
			filepath.Walk(fullPath, func(path string, info os.FileInfo, err error) error {
				if err != nil || info.IsDir() {
					return nil
				}
				rel, _ := filepath.Rel(dir, path)
				b, err := os.ReadFile(path)
				if err != nil {
					return nil
				}
				out = append(out, storage.FileData{Path: filepath.ToSlash(rel), Content: b})
				totalFiles++
				totalSize += info.Size()
				console.PrintInfo(fmt.Sprintf("Preparing: %s (%d bytes)", rel, info.Size()))
				console.PrintInfo(fmt.Sprintf("Running total: %d files, %d bytes", totalFiles, totalSize))
				return nil
			})
		} else {
			rel, _ := filepath.Rel(dir, fullPath)
			b, err := os.ReadFile(fullPath)
			if err != nil {
				continue
			}
			out = append(out, storage.FileData{Path: filepath.ToSlash(rel), Content: b})
			totalFiles++
			totalSize += info.Size()
			console.PrintInfo(fmt.Sprintf("Preparing: %s (%d bytes)", rel, info.Size()))
			console.PrintInfo(fmt.Sprintf("Running total: %d files, %d bytes", totalFiles, totalSize))
		}
	}
	return out
}

// fileHash returns the SHA256 hash of a file
func fileHash(path string) (string, error) {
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
