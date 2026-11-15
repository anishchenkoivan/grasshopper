package utils

var lc = [16]byte{148, 32, 133, 16, 194, 192, 1, 251, 1, 192, 194, 16, 133, 32, 148, 1}

func gf(a, b byte) byte {
	var c byte
	for range 8 {
		if b&1 != 0 {
			c ^= a
		}
		if a&0x80 != 0 {
			a = a<<1 ^ 0xC3 // 11000011
		} else {
			a <<= 1
		}
		b >>= 1
	}
	return c
}

func r(block *[16]byte) {
	temp := block[15]
	for i := range 15 {
		temp ^= gf(block[i], lc[i])
	}
	copy(block[1:], block[:15])
	block[0] = temp
}

func L(block *[16]byte) {
	for range 16 {
		r(block)
	}
}

func rReverse(block *[16]byte) {
	var feedback byte
	for i := range 15 {
		feedback ^= gf(block[i+1], lc[i])
	}
	recovered := block[0] ^ feedback
	copy(block[:15], block[1:])
	block[15] = recovered
}

func LReverse(block *[16]byte) {
	for range 16 {
		rReverse(block)
	}
}
