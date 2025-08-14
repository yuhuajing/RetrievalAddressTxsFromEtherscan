package chain

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
)

func WalletNonce(ctx context.Context, wallet common.Address) (uint64, error) {
	nonce, err := client.PendingNonceAt(ctx, wallet)
	return nonce, err
}
