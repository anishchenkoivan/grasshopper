package kuznyechik

import "github.com/anishchenkoivan/grasshopper/kuznyechik/internal/utils"

type Kuznyechik struct {
	key [32]byte
}

func NewKuznyechik(key [32]byte) *Kuznyechik {
	return &Kuznyechik{key: key}
}

func xor(block *[16]byte, key *[16]byte) {
	for i := range 16 {
		block[i] ^= key[i]
	}
}

// TODO: Key may be taken by value
func EncryptBlock(block *[16]byte, key *[32]byte) {
	roundKeys := utils.GetRoundKeys(key)
	for i := range 9 {
		xor(block, &roundKeys[i])
		utils.S(block)
		utils.L(block)
	}
	xor(block, &roundKeys[9])
}

func (k *Kuznyechik) Encrypt(data []byte) {
	roundKeys := utils.GetRoundKeys(&k.key)
	blocksCount := len(data) / 16
	for i := range blocksCount {
		block := (*[16]byte)(data[i*16 : i*16+16])
		for j := range 9 {
			xor(block, &roundKeys[j])
			utils.S(block)
			utils.L(block)
		}
		xor(block, &roundKeys[9])
	}
}
