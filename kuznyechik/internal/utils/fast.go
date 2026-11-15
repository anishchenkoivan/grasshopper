package utils

var LsTable [16][256][16]byte
var LsTableReady = false

func ComputeLsTable() {
	for position := range 16 {
		for value := range 256 {
			var block [16]byte
			block[position] = pi[value]
			L(&block)
			LsTable[position][value] = block
		}
	}
	LsTableReady = true
}

func FastLs(block *[16]byte) {
	var temp [16]byte
	for position := range 16 {
		Xor(&temp, &LsTable[position][block[position]])
	}
	*block = temp
}
