package main

import (
	"log"

	"github.com/ijufumi/gogmocoin/v2/api/common/consts"
	"github.com/ijufumi/gogmocoin/v2/api/private/rest"
	_ "github.com/joho/godotenv/autoload"
)

func main() {
	client := rest.New()

	// 会員ページで登録・審査済みの出金先アドレスを取得する（参照のみで出金は行わない）。
	res, err := client.WithdrawalAddresses(consts.SymbolBTC)
	if err != nil {
		log.Println(err)
		return
	}
	for _, address := range res.Data.List {
		log.Printf("addressId:%d name:%s address:%s sendable:%t",
			address.AddressID, address.Name, address.Address, address.Sendable)
	}
}
