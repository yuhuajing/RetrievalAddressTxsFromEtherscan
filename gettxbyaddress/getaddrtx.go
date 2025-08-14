package gettxbyaddress

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"
)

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

type ResponseData struct {
	Status  string   `json:"status"`
	Message string   `json:"message"`
	Result  []Result `json:"result"`
}

func GetTxInfoFromEtherScan(addr string, start, end, page, offset int, sort string, apiKey string) (*ResponseData, error) {
	api := fmt.Sprintf("https://api.etherscan.io/v2/api?chainid=56&module=account&action=txlist&address=%s&startblock=%d&endblock=%d&page=%d&offset=%d&sort=%s&apikey=%s", addr, start, end, page, offset, sort, apiKey)
	req, _ := http.NewRequest("GET", api, nil)

	uri, err := url.Parse("http://127.0.0.1:50925")

	client := &http.Client{Timeout: time.Minute * 3, Transport: &http.Transport{
		// 设置代理，从环境变量中获取
		Proxy: http.ProxyURL(uri),
	}}

	resp, err := client.Do(req)
	//for err != nil {
	//	fmt.Println("get request failed:", err)
	//	time.Sleep(10 * time.Second)
	//	resp, err = client.Do(req)
	//}

	if err != nil {
		log.Fatalf("get request err = %v:", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("get txlist response status code %d, body: %s", resp.StatusCode, string(body))
	}

	blocks := ResponseData{}
	_ = json.NewDecoder(resp.Body).Decode(&blocks)
	return &blocks, nil
}
