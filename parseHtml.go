package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/antchfx/htmlquery"
)

func GetFirstTxByAddress(addr string) string {
	data := getHtml(addr)
	if data != "" {
		root, _ := htmlquery.Parse(strings.NewReader(data))
		txHash := htmlquery.Find(root, "//div[@class='card-body d-flex flex-column gap-5']")[1]
		item := htmlquery.Find(txHash, "./div")
		hash := strings.Split(strings.Split(htmlquery.InnerText(item[2]), "from")[0], "Sent")[1]
		return hash
		//fmt.Println(hash)
	}
	return ""
}

func getHtml(etherScanAddr string) string {
	etherScanAddr = strings.ReplaceAll(etherScanAddr, "{addr}", etherScanAddr)
	req, _ := http.NewRequest("GET", etherScanAddr, nil)
	req.Header.Add("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/76.0.3776.0 Safari/537.36")
	client := &http.Client{Timeout: time.Second * 5}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatalln(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		fmt.Println("error for getting data")
		return ""
	}
	data, err := ioutil.ReadAll(resp.Body)
	if err != nil && data == nil {
		log.Fatalln(err)
	}
	return fmt.Sprintf("%s", data)
}
