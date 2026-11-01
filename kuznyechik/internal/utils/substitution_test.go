package utils

import (
	"bytes"
	"testing"

	"github.com/anishchenkoivan/grasshopper/internal/testutil"
)

var SPairs = []testutil.TestPair{
	{
		Decrypted: "ffeeddccbbaa99881122334455667700",
		Encrypted: "b66cd8887d38e8d77765aeea0c9a7efc",
	},
	{
		Decrypted: "b66cd8887d38e8d77765aeea0c9a7efc",
		Encrypted: "559d8dd7bd06cbfe7e7b262523280d39",
	},
	{
		Decrypted: "559d8dd7bd06cbfe7e7b262523280d39",
		Encrypted: "0c3322fed531e4630d80ef5c5a81c50b",
	},
	{
		Decrypted: "0c3322fed531e4630d80ef5c5a81c50b",
		Encrypted: "23ae65633f842d29c5df529c13f5acda",
	},
}

func TestS(t *testing.T) {
	for _, d := range SPairs {
		input := testutil.HexDecode16(d.Decrypted)
		expectedOutput := testutil.HexDecode16(d.Encrypted)
		S(&input)
		if !bytes.Equal(input[:], expectedOutput[:]) {
			t.Errorf("S failed: got %x, expected %x", input, expectedOutput)
		}
	}
}
