package kuznyechik

import (
	"bytes"
	"testing"

	"github.com/anishchenkoivan/grasshopper/internal/testutil"
)

var DecryptedText = testutil.HexDecode16("1122334455667700ffeeddccbbaa9988")
var EncryptedText = testutil.HexDecode16("7f679d90bebc24305a468d42b9d4edcd")

var Key = testutil.HexDecode32("8899aabbccddeeff0011223344556677fedcba98765432100123456789abcdef")

func TestEncrypt(t *testing.T) {
	var inputBuffer = [16]byte{}
	copy(inputBuffer[:], DecryptedText[:])

	EncryptBlock(&inputBuffer, &Key)

	if !bytes.Equal(inputBuffer[:], EncryptedText[:]) {
		t.Errorf("Encrypted text doesn't match: got %x, expected %x", inputBuffer, EncryptedText)
	}
}

func TestKuznyechik_Encrypt(t *testing.T) {
	var inputBuffer = make([]byte, 16)
	copy(inputBuffer, DecryptedText[:])

	k := NewKuznyechik(Key)
	k.Encrypt(&inputBuffer)

	if !bytes.Equal(inputBuffer, EncryptedText[:]) {
		t.Errorf("Encrypted text doesn't match: got %x, expected %x", inputBuffer, EncryptedText)
	}
}

func TestKuznyechik_FastEncrypt(t *testing.T) {
	var inputBuffer = make([]byte, 16)
	copy(inputBuffer, DecryptedText[:])

	k := NewKuznyechik(Key)
	k.FastEncrypt(&inputBuffer)

	if !bytes.Equal(inputBuffer, EncryptedText[:]) {
		t.Errorf("Encrypted text doesn't match: got %x, expected %x", inputBuffer, EncryptedText)
	}
}

func TestKuznyechik_Decrypt(t *testing.T) {
	var inputBuffer = make([]byte, 16)
	copy(inputBuffer, EncryptedText[:])

	k := NewKuznyechik(Key)
	k.Decrypt(&inputBuffer)

	if !bytes.Equal(inputBuffer, DecryptedText[:]) {
		t.Errorf("Decrypted text doesn't match: got %x, expected %x", inputBuffer, DecryptedText)
	}
}

func TestKuznyechik_EncryptCbc(t *testing.T) {
	var inputBuffer = make([]byte, 64)
	sourceData := testutil.PrepareIncrementalTestDataOfBlocks(4)
	iv := testutil.GetRandomIv()

	copy(inputBuffer, sourceData[:])
	k := NewKuznyechik(Key)
	k.EncryptCbc(&inputBuffer, &iv)
	k.DecryptCbcSlow(&inputBuffer, &iv)
	if !bytes.Equal(inputBuffer, sourceData[:]) {
		t.Errorf("Encrypted text doesn't match: got %x, expected %x", inputBuffer, sourceData)
	}
}
