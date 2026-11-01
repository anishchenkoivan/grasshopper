package kuznyechik

import "github.com/anishchenkoivan/grasshopper/kuznyechik/internal/utils"

func xor(block *[16]byte, key *[16]byte) {
	for i := range 16 {
		block[i] ^= key[i]
	}
}

// TODO: Key may be taken by value
func Encrypt(block *[16]byte, key *[32]byte) {
	roundKeys := utils.GetRoundKeys(key)
	for i := range 9 {
		xor(block, &roundKeys[i])
		utils.S(block)
		utils.L(block)
	}
	xor(block, &roundKeys[9])
}
