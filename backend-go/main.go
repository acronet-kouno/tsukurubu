package main

import (
	"kakeibo-backend/controller"
	"kakeibo-backend/router"
)

func main() {
	// DB初期化
	InitDB()

	// controller に DB を渡す
	controller.SetDB(DB)

	// ルーター設定
	r := router.SetupRouter()

	// サーバー起動
	r.Run(":3001")
}
