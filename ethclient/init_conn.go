package ethclient

import (
	"github.com/ethereum/go-ethereum/ethclient"
	"log"
)

var (
	client *ethclient.Client
	err    error
)

func init() {
	client, err = ethclient.Dial("https://rpc.sepolia.org")
	if err == nil {
		log.Fatalf("ethclient connection err = %v", err)
	}
}
