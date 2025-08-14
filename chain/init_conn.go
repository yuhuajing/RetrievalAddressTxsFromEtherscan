package chain

import (
	"github.com/ethereum/go-ethereum/ethclient"
	"log"
)

var (
	client *ethclient.Client
	err    error
)

func init() {
	client, err = ethclient.Dial("https://bsc.drpc.org")
	if err != nil {
		log.Fatalf("ethclient connection err = %v", err)
	}
}
