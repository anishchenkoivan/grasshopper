package testutil

import (
	"crypto/rand"
	"encoding/hex"
)

type TestPair struct {
	Decrypted string
	Encrypted string
}

func HexDecode16(s string) (b [16]byte) {
	if _, err := hex.Decode(b[:], []byte(s)); err != nil {
		panic(err)
	}
	return
}

// TODO: Check if it can be generic
func HexDecode32(s string) (b [32]byte) {
	if _, err := hex.Decode(b[:], []byte(s)); err != nil {
		panic(err)
	}
	return
}

func GetRandomIv() (iv [16]byte) {
	_, err := rand.Read(iv[:])
	if err != nil {
		panic(err)
	}
	return
}
