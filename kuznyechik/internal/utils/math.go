package utils

func Xor(block *[16]byte, value *[16]byte) {
	for i := range 16 {
		block[i] ^= value[i]
	}
}
