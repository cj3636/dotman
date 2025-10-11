//go:build linux

package config

import (
	"bytes"
	"errors"
	"os/exec"
)

// encryptBytesLinux encrypts data using the default GPG keyring.
// It selects the first secret key fingerprint and encrypts to self.
func encryptBytesLinux(plain []byte) ([]byte, error) {
	// List secret keys and get fingerprint
	list := exec.Command("gpg", "--batch", "--with-colons", "--list-secret-keys")
	out, err := list.Output()
	if err != nil {
		return nil, errors.New("gpg list-secret-keys failed; ensure GPG is installed and a key exists")
	}
	var fpr string
	lines := bytes.Split(out, []byte("\n"))
	for _, l := range lines {
		// fpr:<fingerprint>
		if bytes.HasPrefix(l, []byte("fpr:")) {
			parts := bytes.Split(l, []byte(":"))
			if len(parts) >= 10 {
				fpr = string(parts[9])
				break
			}
		}
	}
	if fpr == "" {
		return nil, errors.New("no GPG secret key fingerprint found")
	}
	enc := exec.Command("gpg", "--batch", "--yes", "--encrypt", "--recipient", fpr)
	enc.Stdin = bytes.NewReader(plain)
	var buf bytes.Buffer
	enc.Stdout = &buf
	enc.Stderr = &buf
	if err := enc.Run(); err != nil {
		return nil, errors.New("gpg encrypt failed: " + buf.String())
	}
	return buf.Bytes(), nil
}

func decryptBytesLinux(cipher []byte) ([]byte, error) {
	dec := exec.Command("gpg", "--batch", "--yes", "--quiet", "--no-tty", "--status-fd=2", "--decrypt")
	dec.Stdin = bytes.NewReader(cipher)
	var outBuf bytes.Buffer
	var errBuf bytes.Buffer
	dec.Stdout = &outBuf
	dec.Stderr = &errBuf
	if err := dec.Run(); err != nil {
		return nil, errors.New("gpg decrypt failed: " + errBuf.String())
	}
	return outBuf.Bytes(), nil
}

// EncryptBytes encrypts based on OS.
func EncryptBytes(plain []byte) ([]byte, error) { return encryptBytesLinux(plain) }

// DecryptBytes decrypts based on OS.
func DecryptBytes(cipher []byte) ([]byte, error) { return decryptBytesLinux(cipher) }

// Windows implementation moved to crypto_windows.go
