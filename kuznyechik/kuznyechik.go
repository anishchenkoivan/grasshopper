package kuznyechik

import "github.com/anishchenkoivan/grasshopper/kuznyechik/internal/utils"

type Kuznyechik struct {
	key       [32]byte
	roundKeys [10][16]byte
}

func NewKuznyechik(key [32]byte) *Kuznyechik {
	roundKeys := utils.GetRoundKeys(&key)
	k := &Kuznyechik{
		key:       key,
		roundKeys: roundKeys,
	}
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
	blocksCount := len(*data) / 16
	for i := range blocksCount {
		block := (*[16]byte)((*data)[i*16 : i*16+16])
		for j := range 9 {
			utils.Xor(block, &k.roundKeys[j])
			utils.S(block)
			utils.L(block)
		}
		utils.Xor(block, &k.roundKeys[9])
	}
}

func (k *Kuznyechik) Decrypt(data *[]byte) {
	blocksCount := len(*data) / 16
	for i := range blocksCount {
		block := (*[16]byte)((*data)[i*16 : i*16+16])
		utils.Xor(block, &k.roundKeys[9])
		for j := 8; j >= 0; j-- {
			utils.LReverse(block)
			utils.SReverse(block)
			utils.Xor(block, &k.roundKeys[j])
		}
	}
}

func (k *Kuznyechik) FastEncrypt(data *[]byte) {
	blocksCount := len(*data) / 16
	for i := range blocksCount {
		block := (*[16]byte)((*data)[i*16 : i*16+16])
		for j := range 9 {
			utils.Xor(block, &k.roundKeys[j])
			utils.FastLs(block)
		}
		utils.Xor(block, &k.roundKeys[9])
	}
}

func (k *Kuznyechik) EncryptCbc(data *[]byte, iv *[16]byte) {
	blocksCount := len(*data) / 16
	previousBlock := iv
	for i := range blocksCount {
		currentSlice := (*data)[i*16 : i*16+16]
		pBlock := (*[16]byte)(currentSlice)
		utils.Xor(pBlock, previousBlock)
		k.FastEncrypt(&currentSlice)
		previousBlock = (*[16]byte)(currentSlice)
	}
}

func (k *Kuznyechik) DecryptCbcSlow(data *[]byte, iv *[16]byte) {
	blocksCount := len(*data) / 16
	for i := blocksCount - 1; i > 0; i-- {
		currentSlice := (*data)[i*16 : i*16+16]
		nextSlice := (*data)[(i-1)*16 : (i-1)*16+16]
		cBlock := (*[16]byte)(currentSlice)
		nextBlock := (*[16]byte)(nextSlice)
		k.Decrypt(&currentSlice)
		utils.Xor(cBlock, nextBlock)
	}
	currentSlice := (*data)[0:16]
	cBlock := (*[16]byte)(currentSlice)
	k.Decrypt(&currentSlice)
	utils.Xor(cBlock, iv)
}
