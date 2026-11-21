package kuznyechik

import (
	"testing"

	"github.com/anishchenkoivan/grasshopper/internal/testutil"
)

const inputSizeMb = 10

func BenchmarkKuznyechik_Encrypt(b *testing.B) {
	key := testutil.GenerateKey()
	inputData := testutil.PrepareIncrementalTestData(inputSizeMb)
	kuznyechik := NewKuznyechik(key)

	b.SetBytes(int64(len(inputData)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		kuznyechik.Encrypt(&inputData)
	}
}

func BenchmarkKuznyechik_FastEncrypt(b *testing.B) {
	key := testutil.GenerateKey()
	inputData := testutil.PrepareIncrementalTestData(inputSizeMb)
	kuznyechik := NewKuznyechik(key)

	b.SetBytes(int64(len(inputData)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		kuznyechik.FastEncrypt(&inputData)
	}
}

func BenchmarkKuznyechik_EncryptCbc(b *testing.B) {
	key := testutil.GenerateKey()
	inputData := testutil.PrepareIncrementalTestData(inputSizeMb)
	kuznyechik := NewKuznyechik(key)
	iv := testutil.GetRandomIv()

	b.SetBytes(int64(len(inputData)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		kuznyechik.EncryptCbc(&inputData, &iv)
	}
}
