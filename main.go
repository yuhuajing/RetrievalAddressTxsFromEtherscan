package main

import (
	"context"
	"encoding/csv"
	"fmt"
	"math/big"
	"os"

	"github.com/ethereum/go-ethereum/common"
	"log"

	"main/chain"
	"main/config"
	"main/dbop"

	"main/gettxbyaddress"
	"strconv"
)

func main() {
	//calfee()
	//return
	//dbop.UpdateTxFee()
	//return
	for address, _ := range config.StartFromAddress {
		start, end, total := getRange(address)
		page := total / 100
		if total%100 != 0 {
			page += 1
		}

		for index := 1; index <= page; index++ {
			allTx, _ := gettxbyaddress.GetTxInfoFromEtherScan(address, start, end, index, 100, "asc", "RXMIH6KI95VW75EXAFFJQ1XKCGEYHAY768")
			if len(allTx.Result) != 0 {
				err := dbop.InsertTxlist(allTx.Result)
				if err != nil {
					return
				}

				for _, tx := range allTx.Result {
					logs, err := chain.TxReceiptByHash(context.Background(), common.HexToHash(tx.Hash))
					err = dbop.InsertTxLog(logs)
					if err != nil {
						return
					}
				}
			}
		}
	}
}

func getRange(wallet string) (int, int, int) {
	init_start := config.StartFromAddress[wallet]
	db_start_height, err := dbop.QueryStartBlock()
	if err != nil {
		log.Print(err)
	}

	db_start, err := strconv.Atoi(db_start_height)
	if err != nil {
		log.Print("error parsing start block height")
	}

	latest, err := chain.LatestBlockNum()
	if err != nil {
		log.Print(err)
	}
	total_tx, err := chain.WalletNonce(context.Background(), common.HexToAddress(wallet))
	if err != nil {
		log.Print(err)
	}
	if init_start > db_start {
		return init_start, int(latest), int(total_tx)
	} else {
		return db_start, int(latest), int(total_tx)
	}

}

func calfee() {
	// 打开 CSV 文件
	file, err := os.Open("fee.csv")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	// 读取 CSV 文件
	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		panic(err)
	}

	// 初始化总和
	total0 := big.NewInt(0)
	total1 := big.NewInt(0)
	// 遍历每一行
	for _, record := range records[1:] { // 跳过表头
		if len(record) < 11 {
			continue // 确保有足够的列
		}

		// 获取类型和数字
		dataType := record[8] // 假设最后一列是索引 6
		num1, num2 := record[4], record[5]

		// 将字符串数字转换为 big.Int
		bigInt1, _ := new(big.Int).SetString(num1, 10)
		bigInt2, _ := new(big.Int).SetString(num2, 10)

		// 根据类型进行计算
		if dataType == "collect" {
			total0.Add(total0, bigInt1)
			total1.Add(total1, bigInt2)
		} else if dataType == "decreaseliquidity" {
			total0.Sub(total0, bigInt1)
			total1.Sub(total1, bigInt2)
		}
	}

	// 输出总和
	fmt.Println("Amount0:", total0.String())
	fmt.Println("Amount1:", total1.String())
}
