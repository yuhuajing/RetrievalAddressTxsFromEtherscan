# getAddressAllTransactions

## Compile for MAC
```bash
go build -o ./getAddrAllTxForMac
```
## Compile for Linux
```bash
 CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o ./getAddrAllTxForLinux
```

## Imput parameters
```golang
 ./getAddrAllTxForMac -h  
Usage of ./getAddrAllTxForMac:
  -address string
        Get all transactions of this address
  -endblockNumber int
        Target the end block number, default:latest
  -fromblockNumber int
        Target the beginning block number,default:0
```

## Usage

```golang
./getAddrAllTxForMac  --address="xxx"
```
## Output 

Local CSV file name txInternalRes.csv and txRes.csv

## All Transaction of this address: 0x7F5b9e41D6dcCtxRes.csv

responsed struct:
```golang
type Result struct {
	BlockNumber       string `json:"blockNumber"`
	TimeStamp         string `json:"timeStamp"`
	Hash              string `json:"hash"`
	Nonce             string `json:"nonce"`
	BlockHash         string `json:"blockHash"`
	TransactionIndex  string `json:"transactionIndex"`
	From              string `json:"from"`
	To                string `json:"to"`
	Value             string `json:"value"`
	Gas               string `json:"gas"`
	GasPrice          string `json:"gasPrice"`
	IsError           string `json:"isError"`
	TxReceiptStatus   string `json:"txreceipt_status"`
	Input             string `json:"input"`
	ContractAddress   string `json:"contractAddress"`
	CumulativeGasUsed string `json:"cumulativeGasUsed"`
	GasUsed           string `json:"gasUsed"`
	Confirmations     string `json:"confirmations"`
	MethodId          string `json:"methodId"`
	FunctionName      string `json:"functionName"`
}
```





