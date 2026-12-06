package blockchain

import (
	"fmt"
	"math/big"
)

const targetBits = 16

type ProofOfWork struct {
	block  *Block
	target *big.Int
}

func NewProofOfWork(b *Block) *ProofOfWork {
	target := big.NewInt(1)
	target.Lsh(target, uint(256-targetBits)) // left shift for target
	return &ProofOfWork{b, target}
}

// Run mining loop
func (pow *ProofOfWork) Run() (int, []byte) {
	var hashInt big.Int
	var hash []byte
	nonce := 0

	for {
		hash = pow.block.HashData(nonce)
		hashInt.SetBytes(hash)

		if hashInt.Cmp(pow.target) == -1 {
			fmt.Printf("Mined Block: %x\n", hash)
			break
		} else {
			nonce++
		}
	}

	return nonce, hash
}

// Validate a block
func (pow *ProofOfWork) Validate() bool {
	var hashInt big.Int
	hash := pow.block.HashData(pow.block.Nonce)
	hashInt.SetBytes(hash)

	return hashInt.Cmp(pow.target) == -1
}
