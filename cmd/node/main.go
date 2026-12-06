package main

import (
	"blockchain_go/blockchain"
	"blockchain_go/network"
	"fmt"
)

func main() {
	bc := blockchain.NewBlockchain()
	node := &network.Node{
		Address:    "localhost:3001",
		Blockchain: bc,
		Peers:      []string{},
	}

	fmt.Println("=== Node Starting ===")
	node.Listen() // blocks and listens forever
}
