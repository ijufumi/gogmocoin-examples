package main

import (
	"log"

	"github.com/ijufumi/gogmocoin/v2/api/common/consts"
	"github.com/ijufumi/gogmocoin/v2/api/private/rest"
	_ "github.com/joho/godotenv/autoload"
)

func main() {
	client := rest.New()
	accountMarginRes, err := client.AccountMargin()
	if err != nil {
		log.Println(err)
		return
	}
	log.Printf("result:%+v", accountMarginRes)

	data := accountMarginRes.Data
	// 暗号資産FX向けの取引余力（担保の暗号資産評価額を含む）と、現物取引向けの取引余力。
	log.Printf("availableAmount:%s availableAmountForSpot:%s", data.AvailableAmount, data.AvailableAmountForSpot)
	log.Printf("marginRatio:%s%% transferableAmount:%s", data.MarginRatio, data.TransferableAmount)
	if data.MarginCallStatus != consts.MarginCallStatusNormal {
		log.Printf("warning: marginCallStatus is %s", data.MarginCallStatus)
	}
}
