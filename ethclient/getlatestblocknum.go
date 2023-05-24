package ethclient

import (
	"context"
)

func GetLatestBlockNum() int64 {
	blockNum, _ := client.BlockNumber(context.Background())
	return int64(blockNum)
}
