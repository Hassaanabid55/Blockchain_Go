package main

import (
	"blockchain_go/blockchain"
	"fmt"
)

func main() {
	bc := blockchain.NewBlockchain()
	fmt.Println("=== Blockchain Initialized ===")

	// Add blocks as strings
	bc.AddBlock("Alice pays Bob 5 BTC")
	bc.AddBlock("Bob pays Charlie 2 BTC")
	bc.AddBlock("Charlie pays Dave 1 BTC")

	// Print the blockchain
	fmt.Println("========== BLOCKCHAIN ==========")
	bc.PrintChain()
}
