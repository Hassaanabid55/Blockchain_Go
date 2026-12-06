package wallet

import (
	"blockchain_go/blockchain"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"math/big"
)

type Wallet struct {
	PrivateKey *ecdsa.PrivateKey
	PublicKey  ecdsa.PublicKey
}

// New wallet
func NewWallet() *Wallet {
	priv, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	return &Wallet{
		PrivateKey: priv,
		PublicKey:  priv.PublicKey,
	}
}

// Wallet address
func (w *Wallet) Address() string {
	pubBytes := append(w.PublicKey.X.Bytes(), w.PublicKey.Y.Bytes()...)
	hash := sha256.Sum256(pubBytes)
	return fmt.Sprintf("%x", hash[:])
}

// Sign a blockchain transaction
func (w *Wallet) SignTransaction(tx *blockchain.Transaction) {
	txData := []byte(fmt.Sprintf("%s%s%f", tx.From, tx.To, tx.Amount))
	hash := sha256.Sum256(txData)
	r, s, _ := ecdsa.Sign(rand.Reader, w.PrivateKey, hash[:])
	tx.Sig = append(r.Bytes(), s.Bytes()...)
}

// Verify transaction signature
func (w *Wallet) VerifyTransaction(tx *blockchain.Transaction) bool {
	txData := []byte(fmt.Sprintf("%s%s%f", tx.From, tx.To, tx.Amount))
	hash := sha256.Sum256(txData)

	r := big.Int{}
	s := big.Int{}
	r.SetBytes(tx.Sig[:len(tx.Sig)/2])
	s.SetBytes(tx.Sig[len(tx.Sig)/2:])

	return ecdsa.Verify(&w.PublicKey, hash[:], &r, &s)
}
