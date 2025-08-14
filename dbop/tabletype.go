package dbop

type TxList struct {
	BlockNumber       string `json:"blockNumber"`
	BlockHash         string `json:"blockHash"`
	TimeStamp         string `json:"timeStamp"`
	Hash              string `json:"hash"`
	Nonce             string `json:"nonce"`
	TransactionIndex  string `json:"transactionIndex"`
	From              string `json:"from"`
	To                string `json:"to"`
	Value             string `json:"value"`
	Gas               string `json:"gas"`
	GasPrice          string `json:"gasPrice"`
	Input             string `json:"input"`
	MethodId          string `json:"methodId"`
	FunctionName      string `json:"functionName"`
	ContractAddress   string `json:"contractAddress"`
	CumulativeGasUsed string `json:"cumulativeGasUsed"`
	TxreceiptStatus   string `json:"txreceipt_status"`
	GasUsed           string `json:"gasUsed"`
	Confirmations     string `json:"confirmations"`
	IsError           string `json:"isError"`
}

type TxLogs struct {
	//Id          string `json:"id" gorm:"primary_key"`
	BlockNumber uint64 `json:"blockNumber"`
	From        string `json:"from"`
	Pool        string `json:"pool"`
	Topic       string `json:"topic" gencodec:"required"`
	Amount0     string `json:"amount0" gencodec:"required"`
	Amount1     string `json:"amount1" gencodec:"required"`
	TxHash      string `json:"hash" gencodec:"required"`
	LogIndex    uint   `json:"index"`
	Type        string `json:"type"`
}
