package main

import (
	"flag"
	"fmt"
	"main/ethclient"
	"main/export"
	"main/gettxbyaddress"
	"strconv"
	"time"
)

var (
	address                          string
	startBlockHeight, endBlockHeight int
	latestblockNum                   int64
	apiKey                           = "KXTV96AQDTB5F1M6CKPSJH69ZJ7EF5R713"
	endblockNum                      = int64(0)
	count                            = 0
)

func main() {
	flag.StringVar(&address, "address", "", "Get all transactions of this address")
	flag.IntVar(&startBlockHeight, "fromblockNumber", 0, "Target the beginning block number,default:0")
	flag.IntVar(&endBlockHeight, "endblockNumber", 0, "Target the end block number, default:latest")
	flag.Parse()

	// if address == "" || !addresscheck.CheckAddress(address) {
	// 	fmt.Println("Provide address or an invalid address")
	// 	return
	// }

	if endBlockHeight == 0 {
		latestblockNum = ethclient.GetLatestBlockNum()
	} else {
		latestblockNum = int64(endBlockHeight)
	}

	startblock, _ := gettxbyaddress.GetTxInfoFromEtherScan(address, 0, latestblockNum, 1, 1, "asc", apiKey)
	startblockNum := startblock.Result[0].BlockNumber
	_startblockNum, _ := strconv.Atoi(startblockNum)

	if startBlockHeight > _startblockNum {
		_startblockNum = startBlockHeight
	}

	for _startblockNum < int(latestblockNum) {
		endblockNum = int64(_startblockNum) + 50000
		if endblockNum > latestblockNum {
			endblockNum = latestblockNum
		}
		lastblock, _ := gettxbyaddress.GetTxInfoFromEtherScan(address, int64(_startblockNum), endblockNum, 100, 100, "asc", apiKey)

		for len(lastblock.Result) == 100 {
			endblockNum -= 5000
			time.Sleep(1 * time.Second)
		}
		if parseTxArray(int64(_startblockNum), endblockNum) {
			_startblockNum = int(endblockNum)
		}
	}
}

func parseTxArray(start, end int64) bool {
	page := 1
	for page <= 100 {
		transactionsArray, _ := gettxbyaddress.GetTxInfoFromEtherScan(address, start, end, page, 100, "asc", apiKey)
		count++
		if count == 5 {
			time.Sleep(1 * time.Second)
			count = 0
		}

		if len(transactionsArray.Result) > 0 {
			err := export.ParseTxToCSV(&transactionsArray.Result, apiKey)
			if err != nil {
				return false
			} else {
				time.Sleep(1 * time.Second)
				err = parseInternalTxArray(&transactionsArray.Result)
				if err != nil {
					return false
				} else {
					time.Sleep(1 * time.Second)
				}
			}
		}

		if len(transactionsArray.Result) == 100 {
			page += 1
		} else {
			break
		}
	}
	return true
}

func parseInternalTxArray(res *[]gettxbyaddress.Result) error {
	err := export.ParseInTxToCSV(res, apiKey)
	if err != nil {
		return fmt.Errorf("open txInternalRes failed %v", err)
	}
	return nil
}
