package main

import (
	"blockchain_go/blockchain"
	"fmt"
)

func main() {
	bc := blockchain.NewBlockchain()

	bc.AddBlock("Alice pays Bob 5 BTC")
	bc.AddBlock("Bob pays Charlie 2 BTC")
	bc.AddBlock("Charlie pays Dave 1 BTC")

	fmt.Println("========== BLOCKCHAIN ==========")
	bc.PrintChain()

	fmt.Println("\n========== BEFORE TAMPERING ==========")
	testBlockchain(bc)

	// Tamper with a block
	for _, block := range bc.Blocks {
		if string(block.Data) == "Alice pays Bob 5 BTC" {
			fmt.Println("\n*** TAMPERING WITH BLOCK ***")
			block.Data = []byte("Alice pays Bob 1000 BTC")
		}
	}

	fmt.Println("\n========== AFTER TAMPERING ==========")
	testBlockchain(bc)
}

func testBlockchain(bc *blockchain.Blockchain) {
	// Validate entire chain
	if bc.ValidateChain() {
		fmt.Println("Blockchain validation: VALID")
	} else {
		fmt.Println("Blockchain validation: INVALID")
	}

	// Try retrieving last block
	block, ok := bc.GetBlock(bc.LastHash)
	if ok {
		fmt.Println("Last block retrieval: VALID")
		fmt.Println("Last block data:", string(block.Data))
	} else {
		fmt.Println("Last block retrieval: INVALID (tampered)")
	}
}
