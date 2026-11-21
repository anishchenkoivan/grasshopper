package testutil

import "crypto/rand"

func PrepareIncrementalTestData(sizeMb uint32) []byte {
	data := make([]byte, sizeMb<<20)
	for i := range data {
		data[i] = byte(i)
	}
	return data
}

func PrepareIncrementalTestDataOfBlocks(blockCount uint32) []byte {
	data := make([]byte, 16*blockCount)
	for i := range data {
		data[i] = byte(i)
	}
	return data
}

func GenerateKey() (k [32]byte) {
	if _, err := rand.Read(k[:]); err != nil {
		panic(err)
	}
	return
}
