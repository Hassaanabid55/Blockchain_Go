package blockchain

import (
	"fmt"
)

type Transaction struct {
	From   string
	To     string
	Amount float64
	Sig    []byte
}

// Serialize transaction to string for storing in block
func (tx *Transaction) String() string {
	return tx.From + "->" + tx.To + ":" + fmt.Sprintf("%f", tx.Amount)
}
