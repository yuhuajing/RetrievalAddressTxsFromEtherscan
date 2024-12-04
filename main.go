package main

import (
	"flag"
	"fmt"
	"main/addresscheck"
	"main/ethclient"
	"main/export"
	"main/gettxbyaddress"
	"strconv"
	"time"
)

var (
	address                          string
	startBlockHeight, endBlockHeight int64
	//from                             int64
	apiKey = ""
	//to                               = int64(0)
	count = 0
)

func main() {
	flag.StringVar(&address, "address", "", "Get all transactions of this address")
	flag.Int64Var(&startBlockHeight, "from", 0, "Target the beginning block number,default:0")
	flag.Int64Var(&endBlockHeight, "to", 0, "Target the end block number, default:latest")
	flag.Parse()

	if address == "" || !addresscheck.CheckAddress(address) {
		fmt.Println("Provide address or an invalid address")
		return
	}

	if endBlockHeight == 0 {
		endBlockHeight = ethclient.GetLatestBlockNum()
	}

	firstTxBlock, _ := gettxbyaddress.GetTxInfoFromEtherScan(address, startBlockHeight, endBlockHeight, 1, 1, "asc", apiKey)
	firstTxBlockNumber := firstTxBlock.Result[0].BlockNumber
	_firstNum, _ := strconv.Atoi(firstTxBlockNumber)

	if startBlockHeight < int64(_firstNum) {
		startBlockHeight = int64(_firstNum)
	}

	for startBlockHeight < endBlockHeight {
		to := startBlockHeight + 50000
		if to > endBlockHeight {
			to = endBlockHeight
		}
		allTx, _ := gettxbyaddress.GetTxInfoFromEtherScan(address, startBlockHeight, to, 100, 100, "asc", apiKey)

		if len(allTx.Result) == 100 {
			to -= 5000
			//time.Sleep(1 * time.Second)
		}

		if parseTxArray(startBlockHeight, to) {
			startBlockHeight = to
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
