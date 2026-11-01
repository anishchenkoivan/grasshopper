package utils

import (
	"bytes"
	"testing"

	"github.com/anishchenkoivan/grasshopper/internal/testutil"
)

var LPairs = []testutil.TestPair{
	{
		Decrypted: "64a59400000000000000000000000000",
		Encrypted: "d456584dd0e3e84cc3166e4b7fa2890d",
	},
	{
		Decrypted: "d456584dd0e3e84cc3166e4b7fa2890d",
		Encrypted: "79d26221b87b584cd42fbc4ffea5de9a",
	},
	{
		Decrypted: "79d26221b87b584cd42fbc4ffea5de9a",
		Encrypted: "0e93691a0cfc60408b7b68f66b513c13",
	},
	{
		Decrypted: "0e93691a0cfc60408b7b68f66b513c13",
		Encrypted: "e6a8094fee0aa204fd97bcb0b44b8580",
	},
}

func TestL(t *testing.T) {
	for _, d := range LPairs {
		input := testutil.HexDecode16(d.Decrypted)
		expectedOutput := testutil.HexDecode16(d.Encrypted)
		L(&input)
		if !bytes.Equal(input[:], expectedOutput[:]) {
			t.Errorf("L failed: got %x, expected %x", input, expectedOutput)
		}
	}
}

func TestLReverse(t *testing.T) {

}
