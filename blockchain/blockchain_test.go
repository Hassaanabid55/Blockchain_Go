package blockchain

import "testing"

func TestValidateChainDetectsTampering(t *testing.T) {
	bc := NewBlockchain()
	bc.AddBlock("Alice pays Bob 5 BTC")
	bc.AddBlock("Bob pays Charlie 2 BTC")
	if !bc.ValidateChain() {
		t.Fatal("fresh chain should be valid")
	}
	for _, b := range bc.Blocks {
		if string(b.Data) == "Alice pays Bob 5 BTC" {
			b.Data = []byte("Alice pays Bob 1000 BTC")
		}
	}
	if bc.ValidateChain() {
		t.Fatal("tampered chain should be invalid")
	}
}
