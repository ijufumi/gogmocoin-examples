package main

import (
	"log"

	"github.com/ijufumi/gogmocoin/v2/api/private/rest"
	_ "github.com/joho/godotenv/autoload"
)

// 以下はサンプル用のダミー値。実行前に自分の出金依頼の値へ置き換えること
// （存在しない値ではエラーになる）。
const (
	// orderID は出金依頼の注文ID。
	orderID = 123456789
	// clientOrderID は出金依頼時に指定したクライアント注文ID（英数字 1〜36 文字）。
	clientOrderID = "withdrawal20261208001"
)

func main() {
	client := rest.New()

	// 注文IDで出金依頼のステータスを照会する。
	byOrderID, err := client.WithdrawalStatusByOrderID(orderID)
	if err != nil {
		log.Println(err)
	} else {
		log.Printf("result:%+v", byOrderID)
	}

	// クライアント注文IDでも照会できる。該当する依頼が無い場合は ERR-5158 が返る。
	byClientOrderID, err := client.WithdrawalStatusByClientOrderID(clientOrderID)
	if err != nil {
		log.Println(err)
		return
	}
	log.Printf("result:%+v", byClientOrderID)
}
