package network

import (
	"blockchain_go/blockchain"
	"encoding/json"
	"fmt"
	"net"
	"sync"
)

type MessageType string

const (
	MSG_BLOCK       MessageType = "BLOCK"
	MSG_TRANSACTION MessageType = "TRANSACTION"
	MSG_PEER        MessageType = "PEER"
)

type Message struct {
	Type MessageType
	Data []byte
}

type Node struct {
	Address    string
	Peers      []string
	Blockchain *blockchain.Blockchain
	Mempool    []*blockchain.Transaction
	Mutex      sync.Mutex
}

// Add peer
func (node *Node) AddPeer(peer string) {
	node.Mutex.Lock()
	defer node.Mutex.Unlock()
	for _, p := range node.Peers {
		if p == peer {
			return
		}
	}
	node.Peers = append(node.Peers, peer)
}

// Broadcast message to peers
func (node *Node) Broadcast(msg Message) {
	for _, peer := range node.Peers {
		go func(p string) {
			conn, err := net.Dial("tcp", p)
			if err != nil {
				return
			}
			defer conn.Close()
			json.NewEncoder(conn).Encode(msg)
		}(peer)
	}
}

// Handle incoming messages
func (node *Node) HandleMessage(msg Message) {
	switch msg.Type {
	case MSG_BLOCK:
		var blockData string
		json.Unmarshal(msg.Data, &blockData)
		node.Blockchain.AddBlock(blockData)
	case MSG_TRANSACTION:
		var tx blockchain.Transaction
		json.Unmarshal(msg.Data, &tx)
		node.Mutex.Lock()
		node.Mempool = append(node.Mempool, &tx)
		node.Mutex.Unlock()
	case MSG_PEER:
		var peerAddr string
		json.Unmarshal(msg.Data, &peerAddr)
		node.AddPeer(peerAddr)
	}
}

// Listen for incoming TCP connections
func (node *Node) Listen() {
	ln, err := net.Listen("tcp", node.Address)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Node listening on %s\n", node.Address)
	for {
		conn, _ := ln.Accept()
		go func(c net.Conn) {
			var msg Message
			json.NewDecoder(c).Decode(&msg)
			node.HandleMessage(msg)
			c.Close()
		}(conn)
	}
}
