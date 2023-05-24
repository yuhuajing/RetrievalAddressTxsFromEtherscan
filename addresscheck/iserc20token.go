package addresscheck

import (
	"encoding/json"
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
	url := fmt.Sprintf("https://api.etherscan.io/api?module=stats&action=tokensupply&contractaddress=%s&apikey=%s", addr, apiKey)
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
		return false, fmt.Errorf("http code:%d", resp.StatusCode)
	}

	blocks := ERC20{}
	err = json.NewDecoder(resp.Body).Decode(&blocks)
	if err != nil {
		fmt.Println(err)
	}
	totalSupply, _ := strconv.Atoi(blocks.Result)
	return totalSupply > 0, nil
}
