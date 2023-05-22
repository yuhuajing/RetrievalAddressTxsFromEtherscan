package main

import (
	"strconv"
	"time"
)

var (
	etherScanAddr = "https://etherscan.io/address/{addr}"
	//dnsCacheRefreshInterval = 5 * time.Minute
)

func main() {
	// firstTxHash := ""
	// for {
	// 	firstTxHash = GetFirstTxByAddress("0xdafea492d9c6733ae3d56b7ed1adb60692c98bc5")
	// 	if firstTxHash != "" {
	// 		break
	// 	}
	// }
	//startblockNum := getBlockNumFromTxHash(firstTxHash)
	addr := "0xdafea492d9c6733ae3d56b7ed1adb60692c98bc5"
	latestblockNum := getLatestBlockNum()
	startblock := getTxInfoFromEtherScan(addr, 0, latestblockNum, 1, 1, "asc")
	startblockNum := startblock.Result[0].BlockNumber
	//_startblockNum := int(startblockNum)
	_startblockNum, _ := strconv.Atoi(startblockNum)
	endblockNum := int64(0)

	// ticker1 := time.NewTicker(1 * time.Second)
	// defer ticker1.Stop()
	//for range ticker1.C {}
	for _startblockNum <= int(latestblockNum) {
		endblockNum = int64(_startblockNum) + 1000
		if endblockNum > latestblockNum {
			endblockNum = latestblockNum
		}
		for i := 1; i <= 100; i++ {
			if i%5 == 0 {
				time.Sleep(1 * time.Second)
			}
			transactionsArray := getTxInfoFromEtherScan(addr, int64(_startblockNum), endblockNum, i, 100, "asc")
			if len(transactionsArray.Result) == 0 {
				break
			}
			parseTxToCSV(transactionsArray.Result)
		}
		_startblockNum = int(endblockNum)
	}
}
