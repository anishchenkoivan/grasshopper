package kuznyechik

import (
	"testing"

	"github.com/anishchenkoivan/grasshopper/internal/testutil"
)

const inputSizeMb = 10

func BenchmarkEncrypt(b *testing.B) {
	key := testutil.GenerateKey()
	inputData := testutil.PrepareIncrementalTestData(inputSizeMb)
	kuznyechik := NewKuznyechik(key)

	b.SetBytes(int64(len(inputData)))
	b.ResetTimer()
	kuznyechik.Encrypt(inputData)
}
