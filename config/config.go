package config

import (
	"github.com/ethereum/go-ethereum/common"
)

var (
	StartFromAddress map[string]int
)

type TxList struct {
	chainTd    string
	Module     string
	action     string
	address    string
	startBlock int
	endBlock   int
	Page       int
	Offset     int
	Sort       string
	APIKey     string
}

func init() {
	StartFromAddress = make(map[string]int)
	StartFromAddress[common.HexToAddress("").Hex()] = 0
	StartFromAddress[common.HexToAddress("").Hex()] = 0
	StartFromAddress[common.HexToAddress("").Hex()] = 0
}
