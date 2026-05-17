package main

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"time"
)

func main() {
	fmt.Println("--- 簡易パスワード生成機 ---")

	// デフォルトの長さは 12 桁にする
	passwordLength := 12

	// もしコマンドラインから引数が渡されていたら、それを長さに設定する
	if len(os.Args) > 1 {
		// 文字列を数値（整数）に変換
		requestedLength, err := strconv.Atoi(os.Args[1])
		if err == nil && requestedLength > 0 {
			passwordLength = requestedLength
		} else {
			fmt.Println("[注意] 有効な数字を指定してください。デフォルトの12桁で生成します。")
		}
	}

	// ランダムのシード値を初期化
	rand.Seed(time.Now().UnixNano())

	charset := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	password := ""

	for i := 0; i < passwordLength; i++ {
		randomIndex := rand.Intn(len(charset))
		password += string(charset[randomIndex])
	}

	fmt.Printf("%d桁のパスワードを生成しました: %s\n", passwordLength, password)
}
