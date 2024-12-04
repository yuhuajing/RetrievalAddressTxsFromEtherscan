package export

import (
	"encoding/csv"
	"fmt"
	"os"
)

var (
	AddressToERC20 map[string]bool
)

func init() {
	AddressToERC20 = make(map[string]bool)
	fh, err := os.OpenFile("txRes.csv", os.O_RDONLY, 0644)
	if err != nil {
		file, err := os.OpenFile("txRes.csv", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			fmt.Println("Failed to open file:", err)
			return
		}
		defer func(file *os.File) {
			err := file.Close()
			if err != nil {

			}
		}(file)
		writer := csv.NewWriter(file)
		defer writer.Flush()
		err = writer.Write([]string{"blockNumber", "timeStamp", "hash", "nonce", "blockHash", "transactionIndex", "from", "to", "ERC20", "value", "gas", "gasPrice", "isError", "txreceipt_status", "input", "cumulativeGasUsed", "gasUsed", "confirmations", "methodId", "functionName"})
		if err != nil {
			return
		}
	}
	defer func(fh *os.File) {
		err := fh.Close()
		if err != nil {

		}
	}(fh)

	info, err := os.OpenFile("txInternalRes.csv", os.O_RDONLY, 0644)
	if err != nil {
		file, err := os.OpenFile("txInternalRes.csv", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			fmt.Println("Failed to open file:", err)
			return
		}
		defer func(file *os.File) {
			err := file.Close()
			if err != nil {

			}
		}(file)
		writer := csv.NewWriter(file)
		defer writer.Flush()
		err = writer.Write([]string{"hash", "blockNumber", "timeStamp", "from", "FromERC20", "to", "ToERC20", "value", "contractaddress", "input", "type", "gas", "gasUsed", "isError", "errCode"})
		if err != nil {
			return
		}
	}
	defer func(info *os.File) {
		err := info.Close()
		if err != nil {

		}
	}(info)
}
