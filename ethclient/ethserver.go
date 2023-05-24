package ethclient

import (
	"github.com/ethereum/go-ethereum/ethclient"
)

var (
	client, _ = ethclient.Dial("https://cloudflare-eth.com")
)
