package export

import "main/addresscheck"

func checkmapERC20(address, apiKey string) string {
	if !AddressToERC20[address] {
		isERC, _ := addresscheck.CheckIsERC20(address, apiKey)
		if isERC {
			AddressToERC20[address] = true

		}
	} else {
		return "ERC20"
	}
	return ""
}
