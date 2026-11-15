package utils

import "unsafe"

var LsTable [16][256][2]uint64
var LsTableReady = false

func ComputeLsTable() {
	for position := range 16 {
		for value := range 256 {
			var block [16]byte
			block[position] = pi[value]
			L(&block)
			LsTable[position][value] = *(*[2]uint64)(unsafe.Pointer(&block))
		}
	}
	LsTableReady = true
}

func FastLs(block *[16]byte) {
	var hi, lo uint64
	for position := range 16 {
		row := &LsTable[position][block[position]]
		hi ^= row[0]
		lo ^= row[1]
	}
	*(*[2]uint64)(unsafe.Pointer(block)) = [2]uint64{hi, lo}
}
