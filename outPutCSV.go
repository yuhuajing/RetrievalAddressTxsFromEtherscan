package main

import (
	"encoding/csv"
	"fmt"
	"os"
)

func init() {
	fh, err := os.OpenFile(addr[0:15]+"txRes.csv", os.O_RDONLY, 0644)
	defer fh.Close()
	if err != nil {
		file, err := os.OpenFile(addr[0:15]+"txRes.csv", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			fmt.Println("Failed to open file:", err)
			return
		}
		defer file.Close()
		writer := csv.NewWriter(file)
		defer writer.Flush()
		writer.Write([]string{"blockNumber", "timeStamp", "hash", "nonce", "blockHash", "transactionIndex", "from", "to", "ERC20", "value", "gas", "gasPrice", "isError", "txreceipt_status", "input", "cumulativeGasUsed", "gasUsed", "confirmations", "methodId", "functionName"})
	}

	infh, err := os.OpenFile(addr[0:15]+"txInternalRes.csv", os.O_RDONLY, 0644)
	defer infh.Close()
	if err != nil {
		file, err := os.OpenFile(addr[0:15]+"txInternalRes.csv", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			fmt.Println("Failed to open file:", err)
			return
		}
		defer file.Close()
		writer := csv.NewWriter(file)
		defer writer.Flush()
		writer.Write([]string{"hash", "blockNumber", "timeStamp", "from", "FromERC20", "to", "ToERC20", "value", "contractaddress", "input", "type", "gas", "gasUsed", "isError", "errCode"})
	}

}

func parseTxToCSV(res []Result) {
	file, err := os.OpenFile(addr[0:15]+"txRes.csv", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Println("Failed to open txRes file:", err)
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()
	ERC20 := ""
	for _, txRes := range res {
		if !addressToERC20[txRes.To] {
			if checkIsERC20(txRes.To) {
				ERC20 = "ERC20"
				addressToERC20[txRes.To] = true
			}
		} else {
			ERC20 = "ERC20"
		}

		writer.Write([]string{
			txRes.BlockNumber,
			txRes.TimeStamp,
			txRes.Hash,
			txRes.Nonce,
			txRes.BlockHash,
			txRes.TransactionIndex,
			txRes.From,
			txRes.To,
			ERC20,
			txRes.Value,
			txRes.Gas,
			txRes.GasPrice,
			txRes.IsError,
			txRes.TxReceiptStatus,
			txRes.Input,
			txRes.ContractAddress,
			txRes.CumulativeGasUsed,
			txRes.GasUsed,
			txRes.Confirmations,
			txRes.MethodId,
			txRes.FunctionName,
		})
	}
}

func parseInTxToCSV(res []Result) {
	file, err := os.OpenFile(addr[0:15]+"txInternalRes.csv", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Println("Failed to open txInternalRes file:", err)
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	ERC20From := ""
	ERC20To := ""
	for _, txRes := range res {
		interTx := getInternalTxInfoFromEtherScan(txRes.Hash)
		for i := 0; i < len(interTx.InterResult); i++ {

			if !addressToERC20[interTx.InterResult[i].From] {
				if checkIsERC20(interTx.InterResult[i].From) {
					ERC20From = "ERC20"
					addressToERC20[interTx.InterResult[i].From] = true
				}
			} else {
				ERC20From = "ERC20"
			}

			if !addressToERC20[interTx.InterResult[i].To] {
				if checkIsERC20(interTx.InterResult[i].To) {
					ERC20To = "ERC20"
					addressToERC20[interTx.InterResult[i].To] = true
				}
			} else {
				ERC20To = "ERC20"
			}

			writer.Write([]string{
				txRes.Hash,
				interTx.InterResult[i].BlockNumber,
				interTx.InterResult[i].TimeStamp,
				interTx.InterResult[i].From,
				ERC20From,
				interTx.InterResult[i].To,
				ERC20To,
				interTx.InterResult[i].Value,
				interTx.InterResult[i].ContractAddress,
				interTx.InterResult[i].Input,
				interTx.InterResult[i].Type,
				interTx.InterResult[i].Gas,
				interTx.InterResult[i].GasUsed,
				interTx.InterResult[i].IsError,
				interTx.InterResult[i].ErrCode,
			})
		}

	}
}
