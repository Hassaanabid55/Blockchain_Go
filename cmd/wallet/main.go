package main

import (
	"blockchain_go/wallet"
	"fmt"
)

func main() {
	w := wallet.NewWallet()
	fmt.Println("=== Wallet Created ===")
	fmt.Println("Address:", w.Address())
	fmt.Println("Private Key:", w.PrivateKey.D) // keep secret in real apps
}
