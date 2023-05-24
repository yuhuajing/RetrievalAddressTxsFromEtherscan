package main

import (
	"flag"
	"fmt"
	"strconv"
	"time"
)

var (
	etherScanAddr = "https://etherscan.io/address/{addr}"
	//dnsCacheRefreshInterval = 5 * time.Minute
	//addr = "0xdafea492d9c6733ae3d56b7ed1adb60692c98bc5"
	addr                             = "0x7F5b9e41D6dcCf4c1959952ab8d68268dea708D1"
	address                          string
	startBlockHeight, endBlockHeight int
	latestblockNum                   int64
	addressToERC20                   map[string]bool
)

func init() {
	addressToERC20 = make(map[string]bool)

}

func main() {
	jobPool := NewJobPool(3)

	// for i := 0; i < 10; i++ {
	// 	job := Job{func() {
	// 		fmt.Printf("job %d is running by worker \n", i)
	// 	}}
	// 	time.Sleep(1 * time.Second)
	// 	jobPool.Submit(job)
	// }
	defer jobPool.Stop()

	flag.StringVar(&address, "address", "", "Get all transactions of this address")
	flag.IntVar(&startBlockHeight, "blockNumber", 0, "Target the beginning block number,default:0")
	flag.IntVar(&endBlockHeight, "lowblockNumber", 0, "Target the end block number, default:latest")
	flag.Parse()
	// firstTxHash := ""
	// for {
	// 	firstTxHash = GetFirstTxByAddress("0xdafea492d9c6733ae3d56b7ed1adb60692c98bc5")
	// 	if firstTxHash != "" {
	// 		break
	// 	}
	// }
	//startblockNum := getBlockNumFromTxHash(firstTxHash)
	//_startblockNum := int(startblockNum)

	// if address == "" || !checkAddress(address) {
	// 	fmt.Println("Provide address or an invalid address")
	// 	return
	// }

	if endBlockHeight == 0 {
		latestblockNum = getLatestBlockNum()
	} else {
		latestblockNum = int64(endBlockHeight)
	}

	startblock := getTxInfoFromEtherScan(addr, 0, latestblockNum, 1, 1, "asc")
	startblockNum := startblock.Result[0].BlockNumber
	_startblockNum, _ := strconv.Atoi(startblockNum)

	if startBlockHeight > _startblockNum {
		_startblockNum = startBlockHeight
	}

	endblockNum := int64(0)
	// ticker1 := time.NewTicker(1 * time.Second)
	// defer ticker1.Stop()
	//for range ticker1.C {}
	count := 0
	latestblockNum = 0
	for _startblockNum < int(latestblockNum) {
		endblockNum = int64(_startblockNum) + 300000
		if endblockNum > latestblockNum {
			endblockNum = latestblockNum
		}
		//fmt.Println(endblockNum)
		for len(getTxInfoFromEtherScan(addr, int64(_startblockNum), endblockNum, 100, 100, "asc").Result) == 100 {
			endblockNum -= 2000
			time.Sleep(1 * time.Second)
		}
		page := 1
		for page <= 100 {
			// time.Sleep(1 * time.Second)
			// job := Job{func() {
			// 	transactionsArray := getTxInfoFromEtherScan(addr, int64(_startblockNum), endblockNum, page, 100, "asc")

			// }}
			// jobPool.Submit(job)
			transactionsArray := getTxInfoFromEtherScan(addr, int64(_startblockNum), endblockNum, page, 100, "asc")
			count++
			if count == 5 {
				time.Sleep(1 * time.Second)
				count = 0
			}
			if len(transactionsArray.Result) > 0 {
				fmt.Println("output")
				fmt.Println(len(transactionsArray.Result))
				parseTxToCSV(transactionsArray.Result)
				parseInTxToCSV(transactionsArray.Result)
				time.Sleep(2 * time.Second)
			}

			if len(transactionsArray.Result) == 100 {
				page += 1
			} else {
				break
			}
		}
		_startblockNum = int(endblockNum)
	}
}
