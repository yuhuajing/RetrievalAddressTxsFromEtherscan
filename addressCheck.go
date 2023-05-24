package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type ERC20 struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Result  string `json:"result"`
}

func checkAddress(addr string) bool {
	// 16 hex 0-f
	re := regexp.MustCompile("0x[0-9a-fA-F]{40}$")
	return re.MatchString(addr)
}

func checkIsERC20(addr string) bool {
	url := "https://api.etherscan.io/api?module=stats&action=tokensupply&contractaddress={addr}&apikey=KXTV96AQDTB5F1M6CKPSJH69ZJ7EF5R713"
	url = strings.ReplaceAll(url, "{addr}", addr)
	req, _ := http.NewRequest("GET", url, nil)
	tr := &http.Transport{
		MaxIdleConns:        100, //最大空闲连接数
		MaxConnsPerHost:     10,
		MaxIdleConnsPerHost: 10,               //每个主机最大空闲连接数
		IdleConnTimeout:     30 * time.Second, //空闲连接超时时间
	}
	client := &http.Client{Timeout: time.Second * 5, Transport: tr}
	resp, err := client.Do(req)
	for err != nil {
		fmt.Println("get request failed:", err)
		time.Sleep(10 * time.Second)
		resp, err = client.Do(req)
		//return false
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Error get:%d\n", resp.StatusCode)
		//return false
	}

	blocks := ERC20{}
	err = json.NewDecoder(resp.Body).Decode(&blocks)
	if err != nil {
		fmt.Println(err)
	}
	totalSupply, _ := strconv.Atoi(blocks.Result)
	return totalSupply > 0
}
