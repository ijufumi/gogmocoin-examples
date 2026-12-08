package main

import (
	"log"

	"github.com/ijufumi/gogmocoin/v2/api/private/rest"
	_ "github.com/joho/godotenv/autoload"
)

// 以下は照会対象のサンプル用ダミー値。実行前に自分の注文の値へ置き換えること
// （存在しない値ではエラーになる）。
const (
	// orderID は照会対象の注文ID。
	orderID = 12345676879
	// clientOrderID は注文時に OrderReq.ClientOrderID で指定したクライアント注文ID（英数字 1〜36 文字）。
	clientOrderID = "myorder20261208001"
)

func main() {
	client := rest.New()

	ordersRes, err := client.Orders(orderID)
	if err != nil {
		log.Println(err)
	} else {
		log.Printf("result:%+v", ordersRes)
	}

	// クライアント注文IDで照会する（可変長引数で複数指定も可能）。
	byClientOrderID, err := client.OrdersByClientOrderIDs(clientOrderID)
	if err != nil {
		log.Println(err)
		return
	}
	log.Printf("result:%+v", byClientOrderID)
}
