package config

import (
	"bytes"
	"errors"
	"os/exec"
	"runtime"
	"unsafe"

	xsw "golang.org/x/sys/windows"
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
	switch runtime.GOOS {
	case "linux":
		return encryptBytesLinux(plain)
	case "windows":
		return encryptBytesWindows(plain)
	default:
		return nil, errors.New("encryption not implemented for this OS")
	}
}

// DecryptBytes decrypts based on OS.
func DecryptBytes(cipher []byte) ([]byte, error) {
	switch runtime.GOOS {
	case "linux":
		return decryptBytesLinux(cipher)
	case "windows":
		return decryptBytesWindows(cipher)
	default:
		return nil, errors.New("decryption not implemented for this OS")
	}
}

// Windows DPAPI encrypt/decrypt
func encryptBytesWindows(plain []byte) ([]byte, error) {
	if len(plain) == 0 {
		return []byte{}, nil
	}
	in := xsw.DataBlob{Size: uint32(len(plain)), Data: &plain[0]}
	var out xsw.DataBlob
	// Use CRYPTPROTECT_LOCAL_MACHINE to bind to machine; omit description/entropy/prompt
	if err := xsw.CryptProtectData(&in, nil, nil, 0, nil, xsw.CRYPTPROTECT_LOCAL_MACHINE, &out); err != nil {
		return nil, err
	}
	defer xsw.LocalFree(xsw.Handle(uintptr(unsafe.Pointer(out.Data))))
	enc := make([]byte, out.Size)
	copy(enc, (*[1 << 30]byte)(unsafe.Pointer(out.Data))[:out.Size:out.Size])
	return enc, nil
}

func decryptBytesWindows(cipher []byte) ([]byte, error) {
	if len(cipher) == 0 {
		return []byte{}, nil
	}
	in := xsw.DataBlob{Size: uint32(len(cipher)), Data: &cipher[0]}
	var out xsw.DataBlob
	if err := xsw.CryptUnprotectData(&in, nil, nil, 0, nil, 0, &out); err != nil {
		return nil, err
	}
	defer xsw.LocalFree(xsw.Handle(uintptr(unsafe.Pointer(out.Data))))
	dec := make([]byte, out.Size)
	copy(dec, (*[1 << 30]byte)(unsafe.Pointer(out.Data))[:out.Size:out.Size])
	return dec, nil
}
