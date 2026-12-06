package blockchain

import (
	"bytes"
	"fmt"
)

type Blockchain struct {
	Blocks   map[string]*Block
	LastHash string
}

func NewBlockchain() *Blockchain {
	genesis := NewGenesisBlock()

	bc := Blockchain{
		Blocks:   make(map[string]*Block),
		LastHash: string(genesis.Hash),
	}

	bc.Blocks[string(genesis.Hash)] = genesis
	return &bc
}

func (bc *Blockchain) AddBlock(data string) {
	prevHash := []byte(bc.LastHash)
	newBlock := NewBlock(data, prevHash)

	bc.Blocks[string(newBlock.Hash)] = newBlock
	bc.LastHash = string(newBlock.Hash)
}

// Validate a single block
func (bc *Blockchain) ValidateBlock(block *Block) bool {
	// 1. Validate hash integrity
	recalculatedHash := block.CalculateHash()
	if !bytes.Equal(recalculatedHash, block.Hash) {
		return false
	}

	// 2. Validate previous block link
	if len(block.PrevBlockHash) > 0 {
		prevBlock, exists := bc.Blocks[string(block.PrevBlockHash)]
		if !exists {
			return false
		}

		if !bytes.Equal(prevBlock.Hash, block.PrevBlockHash) {
			return false
		}
	}

	// 3. Validate Proof of Work
	pow := NewProofOfWork(block)
	if !pow.Validate() {
		return false
	}

	return true
}

// Get block by hash and validate before returning
func (bc *Blockchain) GetBlock(hash string) (*Block, bool) {
	block, exists := bc.Blocks[hash]
	if !exists {
		return nil, false
	}

	if !bc.ValidateBlock(block) {
		return nil, false
	}

	return block, true
}

func (bc *Blockchain) ValidateChain() bool {
	currentHash := bc.LastHash

	for {
		block, exists := bc.Blocks[currentHash]
		if !exists {
			return false
		}

		if !bc.ValidateBlock(block) {
			return false
		}

		if len(block.PrevBlockHash) == 0 {
			break
		}

		currentHash = string(block.PrevBlockHash)
	}

	return true
}

func (bc *Blockchain) PrintChain() {
	currentHash := bc.LastHash

	for {
		block, exists := bc.Blocks[currentHash]
		if !exists {
			break
		}

		fmt.Println("---------------")
		fmt.Printf("Hash: %x\n", block.Hash)
		fmt.Printf("Prev: %x\n", block.PrevBlockHash)
		fmt.Printf("Data: %s\n", block.Data)
		fmt.Printf("Nonce: %d\n", block.Nonce)

		// Move to previous block
		if len(block.PrevBlockHash) == 0 {
			break
		}
		currentHash = string(block.PrevBlockHash)
	}
}
