package main

import (
	"context"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

var (
	client, _ = ethclient.Dial("https://cloudflare-eth.com")
)

func getBlockNumFromTxHash(hash string) int64 {
	txRece, _ := client.TransactionReceipt(context.Background(), common.HexToHash(hash)) //txinfo.Hash())
	blockNum := txRece.BlockNumber.Int64()
	return blockNum
}

func getLatestBlockNum() int64 {
	blockNum, _ := client.BlockNumber(context.Background())
	return int64(blockNum)
}
