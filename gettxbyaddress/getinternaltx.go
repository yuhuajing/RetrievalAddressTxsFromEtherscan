package gettxbyaddress

import (
	"encoding/json"
	"fmt"
	"net/http"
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

func GetInternalTxInfoFromEtherScan(txhash, apiKey string) (*InterResponseData, error) {
	url := fmt.Sprintf("https://api.etherscan.io/api?module=account&action=txlistinternal&txhash=%s&apikey=%s", txhash, apiKey)
	req, _ := http.NewRequest("GET", url, nil)
	client := &http.Client{Timeout: time.Second * 5}
	resp, err := client.Do(req)
	for err != nil {
		fmt.Println("get request failed:", err)
		time.Sleep(10 * time.Second)
		resp, err = client.Do(req)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Error get:%d\n", resp.StatusCode)
		return nil, fmt.Errorf("error http code:%d", resp.StatusCode)
		//return false
	}

	blocks := InterResponseData{}
	_ = json.NewDecoder(resp.Body).Decode(&blocks)
	// if err != nil {
	// 	fmt.Println(err)
	// }
	return &blocks, nil
}
