package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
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

type customTransport struct {
	http.RoundTripper
	//AuthorizationBearerToken string
}

//asc

func getTxInfoFromEtherScan(addr string, start, end int64, page int, offset int, sort string) ResponseData {
	url := "https://api.etherscan.io/api?module=account&action=txlist&address={addr}&startblock={start}&endblock={end}&page={page}&offset={offset}&sort={sort}&apikey=KXTV96AQDTB5F1M6CKPSJH69ZJ7EF5R713"
	url = strings.ReplaceAll(url, "{start}", strconv.Itoa(int(start)))
	url = strings.ReplaceAll(url, "{end}", strconv.Itoa(int(end)))
	url = strings.ReplaceAll(url, "{addr}", addr)
	url = strings.ReplaceAll(url, "{page}", strconv.Itoa(page))
	url = strings.ReplaceAll(url, "{offset}", strconv.Itoa(offset))
	url = strings.ReplaceAll(url, "{sort}", sort)
	req, _ := http.NewRequest("GET", url, nil)
	client := &http.Client{Timeout: time.Second * 5}
	// fcdns := NewCachedDNS(dnsCacheRefreshInterval)
	// client := &http.Client{
	// 	Transport: otelhttp.NewTransport(&customTransport{
	// 		RoundTripper: &http.Transport{
	// 			MaxIdleConns:        100, //最大空闲连接数
	// 			MaxConnsPerHost:     10,
	// 			MaxIdleConnsPerHost: 10,               //每个主机最大空闲连接数
	// 			IdleConnTimeout:     30 * time.Second, //空闲连接超时时间
	// 			DialContext:         fcdns.dialWithCachedDNS,
	// 		},
	// 	}),
	// 	Timeout: 10 * time.Second, // 设置超时时间
	// }
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("get request failed:", err)
		//return false
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Error get:%d\n", resp.StatusCode)
		//return false
	}

	blocks := ResponseData{}
	err = json.NewDecoder(resp.Body).Decode(&blocks)
	if err != nil {
		fmt.Println(err)
	}
	return blocks
}
