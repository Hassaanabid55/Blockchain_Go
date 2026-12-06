package blockchain

import (
	"bytes"
	"crypto/sha256"
	"time"
)

type Block struct {
	Timestamp     int64
	Data          []byte
	PrevBlockHash []byte
	Hash          []byte
	Nonce         int
}

// This function is the SINGLE source of truth for hashing
func (b *Block) HashData(nonce int) []byte {
	data := bytes.Join(
		[][]byte{
			b.PrevBlockHash,
			b.Data,
			IntToHex(b.Timestamp),
			IntToHex(int64(nonce)),
			IntToHex(int64(targetBits)),
		},
		[]byte{},
	)

	hash := sha256.Sum256(data)
	return hash[:]
}

func (b *Block) CalculateHash() []byte {
	return b.HashData(b.Nonce)
}

func NewBlock(data string, prevBlockHash []byte) *Block {
	block := &Block{
		Timestamp:     time.Now().Unix(),
		Data:          []byte(data),
		PrevBlockHash: prevBlockHash,
		Hash:          []byte{},
		Nonce:         0,
	}

	pow := NewProofOfWork(block)
	nonce, hash := pow.Run()

	block.Hash = hash
	block.Nonce = nonce

	return block
}

func NewGenesisBlock() *Block {
	return NewBlock("Genesis Block", []byte{})
}
