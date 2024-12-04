package addresscheck

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

type ERC20 struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Result  string `json:"result"`
}

func CheckIsERC20(addr, apiKey string) (bool, error) {
	if !CheckAddress(addr) {
		return false, errors.New("invalid address")
	}
	url := fmt.Sprintf("https://api.etherscan.io/api?module=stats&action=tokensupply&contractaddress=%s&apikey=%s", addr, apiKey)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return false, err
	}
	client := &http.Client{Timeout: time.Second * 5}
	resp, err := client.Do(req)
	if err != nil {
		return false, fmt.Errorf("do erc20 check request error = %v", err)
		//time.Sleep(10 * time.Second)
		//resp, err = client.Do(req)
	}

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("do erc20 check request error with code:%d", resp.StatusCode)
	}

	blocks := ERC20{}
	err = json.NewDecoder(resp.Body).Decode(&blocks)
	if err != nil {
		return false, fmt.Errorf("decode erc20 response error = %v", err)

	}
	totalSupply, _ := strconv.Atoi(blocks.Result)
	return totalSupply > 0, nil
}
