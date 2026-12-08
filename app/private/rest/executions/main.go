package main

import (
	"log"
	"time"

	"github.com/ijufumi/gogmocoin/v2/api/private/rest"
	_ "github.com/joho/godotenv/autoload"
)

// 以下は約定照会の対象となるサンプル用ダミー値。実行前に自分の注文の値へ
// 置き換えること（存在しない値ではエラーになる）。
const (
	// orderID は約定照会の対象となる注文ID。
	orderID = 103804777
	// clientOrderID は注文時に指定したクライアント注文ID（英数字 1〜36 文字）。
	clientOrderID = "myorder20261208001"
)

func main() {
	client := rest.New()
	executionsRes, err := client.ExecutionsByOrderID(orderID)
	if err != nil {
		log.Println(err)
		return
	}
	log.Printf("result:%+v", executionsRes)

	for _, execution := range executionsRes.Data.List {
		// レート制限に配慮して各リクエストの間隔を空ける。
		time.Sleep(time.Second)
		// 1件の失敗で全体を止めないよう、エラー時は次の約定IDへ進む。
		byID, err := client.ExecutionsByExecutionID(execution.ExecutionID)
		if err != nil {
			log.Println(err)
			continue
		}
		log.Printf("result:%+v", byID)
	}

	// クライアント注文IDで約定を照会する。
	time.Sleep(time.Second)
	byClientOrderID, err := client.ExecutionsByClientOrderID(clientOrderID)
	if err != nil {
		log.Println(err)
		return
	}
	log.Printf("result:%+v", byClientOrderID)
}
