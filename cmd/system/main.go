package main

import (
	"encoding/json"
	"fmt"
	"time"

	"blockchain_go/blockchain"
	"blockchain_go/network"
	"blockchain_go/wallet"
)

func mustJSON(v interface{}) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func main() {
	bc := blockchain.NewBlockchain()
	fmt.Println("=== Blockchain Initialized ===")

	node := &network.Node{
		Address:    "localhost:3001",
		Blockchain: bc,
		Peers:      []string{},
		Mempool:    []*blockchain.Transaction{},
	}

	go node.Listen()
	fmt.Println("=== Node Listening on localhost:3001 ===")

	w := wallet.NewWallet()
	fmt.Println("=== Wallet Created ===")
	fmt.Println("Address:", w.Address())

	time.Sleep(2 * time.Second)

	tx := &blockchain.Transaction{
		From:   w.Address(),
		To:     "recipientAddress123",
		Amount: 10.0,
	}
	w.SignTransaction(tx)
	fmt.Println("=== Transaction Signed ===", tx)

	msg := network.Message{
		Type: network.MSG_TRANSACTION,
		Data: mustJSON(tx),
	}

	node.Broadcast(msg)
	fmt.Println("=== Transaction Broadcasted ===")

	// Mining loop
	for {
		time.Sleep(10 * time.Second)
		node.Mutex.Lock()
		if len(node.Mempool) == 0 {
			node.Mutex.Unlock()
			continue
		}

		fmt.Println("=== Mining Block with Transactions ===")
		data := ""
		for _, tx := range node.Mempool {
			data += tx.From + "->" + tx.To + fmt.Sprintf(":%f", tx.Amount) + "\n"
		}

		bc.AddBlock(data)
		node.Mempool = []*blockchain.Transaction{}
		node.Mutex.Unlock()
		fmt.Println("Block added!")
	}
}
