package helper

import "unsafe"

func BytesToString(v []byte) string {
	return unsafe.String(unsafe.SliceData(v), len(v))
}

func StringToBytes(v string) []byte {
	return unsafe.Slice(unsafe.StringData(v), len(v)) //nolint:gosec
}
