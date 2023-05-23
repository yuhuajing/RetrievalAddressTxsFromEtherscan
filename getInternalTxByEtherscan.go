package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type InterResult struct {
	BlockNumber     string `json:"blockNumber"`
	TimeStamp       string `json:"timeStamp"`
	From            string `json:"from"`
	To              string `json:"to"`
	Value           string `json:"value"`
	ContractAddress string `json:"contractAddress"`
	Input           string `json:"input"`
	Type            string `json:"type"`
	Gas             string `json:"gas"`
	GasUsed         string `json:"gasUsed"`
	IsError         string `json:"isError"`
	ErrCode         string `json:"errCode"`
}

type InterResponseData struct {
	Status      string        `json:"status"`
	Message     string        `json:"message"`
	InterResult []InterResult `json:"result"`
}

//asc

func getInternalTxInfoFromEtherScan(txhash string) InterResponseData {
	url := "https://api.etherscan.io/api?module=account&action=txlistinternal&txhash={txhash}&apikey=KXTV96AQDTB5F1M6CKPSJH69ZJ7EF5R713"
	url = strings.ReplaceAll(url, "{txhash}", txhash)
	req, _ := http.NewRequest("GET", url, nil)
	tr := &http.Transport{
		MaxIdleConns:        100, //最大空闲连接数
		MaxConnsPerHost:     10,
		MaxIdleConnsPerHost: 10,               //每个主机最大空闲连接数
		IdleConnTimeout:     30 * time.Second, //空闲连接超时时间
	}
	client := &http.Client{Timeout: time.Second * 5, Transport: tr}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("get request failed:", err)
		time.Sleep(5 * time.Second)
		resp, _ = client.Do(req)
		//return false
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Error get:%d\n", resp.StatusCode)
		//return false
	}

	blocks := InterResponseData{}
	err = json.NewDecoder(resp.Body).Decode(&blocks)
	if err != nil {
		fmt.Println(err)
	}
	return blocks
}
