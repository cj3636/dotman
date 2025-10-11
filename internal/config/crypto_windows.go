//go:build windows

package config

import (
	"unsafe"

	xsw "golang.org/x/sys/windows"
)

func EncryptBytes(plain []byte) ([]byte, error)  { return encryptBytesWindows(plain) }
func DecryptBytes(cipher []byte) ([]byte, error) { return decryptBytesWindows(cipher) }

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
