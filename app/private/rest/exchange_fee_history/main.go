package main

import (
	"log"
	"time"

	"github.com/ijufumi/gogmocoin/v2/api/private/rest"
	"github.com/ijufumi/gogmocoin/v2/api/private/rest/model"
	_ "github.com/joho/godotenv/autoload"
)

func main() {
	client := rest.New()

	// 取得期間は営業日（YYYYMMDD）で指定する。ToDate は FromDate から最大7日後まで。
	now := time.Now()
	req := model.ExchangeFeeHistoryReq{
		FromDate: now.AddDate(0, 0, -7).Format("20060102"),
		ToDate:   now.Format("20060102"),
		Count:    100,
	}

	// 新しい順に返却されるため、pagination.cursor が空になるまで次ページ（より古い履歴）を取得する。
	for {
		res, err := client.ExchangeFeeHistory(req)
		if err != nil {
			log.Println(err)
			return
		}
		for _, item := range res.Data.List {
			log.Printf("symbol:%s feeType:%s deliveryDate:%s amount:%s",
				item.Symbol, item.FeeType, item.DeliveryDate, item.DeliveryAmount)
		}
		log.Printf("lastFinalizedDate:%s", res.Data.LastFinalizedDate)

		if res.Data.Pagination.Cursor == "" {
			return
		}
		// 次ページは FromDate / ToDate を変えずに cursor だけを指定する。
		req.Cursor = res.Data.Pagination.Cursor
		// レート制限に配慮して各リクエストの間隔を空ける。
		time.Sleep(time.Second)
	}
}
