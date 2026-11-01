package utils

func GetRoundKeys(key *[32]byte) [10][16]byte {
	var roundKeys [10][16]byte
	// TODO: Replace with constant
	c := calculateC()
	// TODO: This vs copy(roundKeys[0][:], key[0:16])
	//roundKeys[0] = [16]byte(key[0:16])
	//roundKeys[1] = [16]byte(key[16:32])
	copy(roundKeys[0][:], key[0:16])
	copy(roundKeys[1][:], key[16:32])

	for i := 1; i <= 4; i++ {
		var a [16]byte
		var b [16]byte
		copy(a[:], roundKeys[2*i-2][:])
		copy(b[:], roundKeys[2*i-1][:])
		for j := range 8 {
			// TODO: Make it in-place with pointers
			a, b = f(a, b, c[8*(i-1)+j])
		}
		roundKeys[2*i] = a
		roundKeys[2*i+1] = b
	}
	return roundKeys
}

func calculateC() (c [32][16]byte) {
	for i := range 32 {
		c[i][15] = byte(i + 1)
		L(&c[i])
	}
	return c
}

func f(left [16]byte, right [16]byte, key [16]byte) ([16]byte, [16]byte) {
	// LSX[k]
	var l [16]byte
	copy(l[:], left[:])

	// X
	for i := range 16 {
		l[i] ^= key[i]
	}

	S(&l)
	L(&l)

	for i := range 16 {
		l[i] ^= right[i]
	}

	return l, left
}
