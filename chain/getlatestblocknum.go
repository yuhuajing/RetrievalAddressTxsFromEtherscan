package chain

import (
	"context"
)

func LatestBlockNum() (uint64, error) {
	blockNum, err := client.BlockNumber(context.Background())
	return blockNum, err
}
