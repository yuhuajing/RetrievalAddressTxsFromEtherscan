package export

import (
	"encoding/csv"
	"fmt"
	"main/gettxbyaddress"

	"os"
)

func ParseInTxToCSV(res *[]gettxbyaddress.Result, apiKey string) error {
	file, err := os.OpenFile("txInternalRes.csv", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Println("Failed to open txInternalRes file:", err)
		return fmt.Errorf("open txInternalRes failed %v", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	for _, txRes := range *res {
		interTx, _ := gettxbyaddress.GetInternalTxInfoFromEtherScan(txRes.Hash, apiKey)
		for i := 0; i < len(interTx.InterResult); i++ {
			ERC20From := checkERC20(interTx.InterResult[i].From, apiKey)
			ERC20To := checkERC20(interTx.InterResult[i].To, apiKey)
			err := writer.Write([]string{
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
			if err != nil {
				return err
			}
		}
	}
	return nil
}
