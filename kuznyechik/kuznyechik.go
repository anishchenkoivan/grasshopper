package kuznyechik

import "github.com/anishchenkoivan/grasshopper/kuznyechik/internal/utils"

type Kuznyechik struct {
	key [32]byte
}

func NewKuznyechik(key [32]byte) *Kuznyechik {
	k := &Kuznyechik{key: key}
	return k
}

// TODO: Key may be taken by value
func EncryptBlock(block *[16]byte, key *[32]byte) {
	roundKeys := utils.GetRoundKeys(key)
	for i := range 9 {
		utils.Xor(block, &roundKeys[i])
		utils.S(block)
		utils.L(block)
	}
	utils.Xor(block, &roundKeys[9])
}

func DecryptBlock(block *[16]byte, key *[32]byte) {
	roundKeys := utils.GetRoundKeys(key)
	utils.Xor(block, &roundKeys[9])
	for i := 8; i >= 0; i-- {
		utils.LReverse(block)
		utils.SReverse(block)
		utils.Xor(block, &roundKeys[i])
	}
}

func (k *Kuznyechik) Encrypt(data *[]byte) {
	roundKeys := utils.GetRoundKeys(&k.key)
	blocksCount := len(*data) / 16
	for i := range blocksCount {
		block := (*[16]byte)((*data)[i*16 : i*16+16])
		for j := range 9 {
			utils.Xor(block, &roundKeys[j])
			utils.S(block)
			utils.L(block)
		}
		utils.Xor(block, &roundKeys[9])
	}
}

func (k *Kuznyechik) Decrypt(data *[]byte) {
	roundKeys := utils.GetRoundKeys(&k.key)
	blocksCount := len(*data) / 16
	for i := range blocksCount {
		block := (*[16]byte)((*data)[i*16 : i*16+16])
		utils.Xor(block, &roundKeys[9])
		for j := 8; j >= 0; j-- {
			utils.LReverse(block)
			utils.SReverse(block)
			utils.Xor(block, &roundKeys[j])
		}
	}
}

func (k *Kuznyechik) FastEncrypt(data *[]byte) {
	roundKeys := utils.GetRoundKeys(&k.key)
	blocksCount := len(*data) / 16
	for i := range blocksCount {
		block := (*[16]byte)((*data)[i*16 : i*16+16])
		for j := range 9 {
			utils.Xor(block, &roundKeys[j])
			utils.FastLs(block)
		}
		utils.Xor(block, &roundKeys[9])
	}
}
