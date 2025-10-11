package config

import (
	"bytes"
	"errors"
	"os/exec"
	"runtime"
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
	dec := exec.Command("gpg", "--batch", "--yes", "--decrypt")
	dec.Stdin = bytes.NewReader(cipher)
	var buf bytes.Buffer
	dec.Stdout = &buf
	dec.Stderr = &buf
	if err := dec.Run(); err != nil {
		return nil, errors.New("gpg decrypt failed: " + buf.String())
	}
	return buf.Bytes(), nil
}

// EncryptBytes encrypts based on OS.
func EncryptBytes(plain []byte) ([]byte, error) {
	if runtime.GOOS == "linux" {
		return encryptBytesLinux(plain)
	}
	// TODO: Windows: implement DPAPI-based encryption as alternative.
	return nil, errors.New("encryption not implemented for this OS")
}

// DecryptBytes decrypts based on OS.
func DecryptBytes(cipher []byte) ([]byte, error) {
	if runtime.GOOS == "linux" {
		return decryptBytesLinux(cipher)
	}
	// TODO: Windows: implement DPAPI-based decryption.
	return nil, errors.New("decryption not implemented for this OS")
}
