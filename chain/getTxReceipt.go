package chain

import (
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func TxReceiptByHash(ctx context.Context, hash common.Hash) ([]*types.Log, error) {
	receipt, err := client.TransactionReceipt(ctx, hash)
	if err != nil {
		return nil, fmt.Errorf("error in getting transactions's receipt: %s", err)
	}
	if receipt.Status == 0 {
		return nil, fmt.Errorf("error in getting transactions's receipt: %s", err)
	}
	return receipt.Logs, nil
}
