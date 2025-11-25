package main

import ("fmt"
"math/rand"
"net/http"
"time")

func main() {
	// Week 03: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 03 課題")

	// 以下に実装してください
	http.HandleFunc("/webfortune", webfortuner)
	http.ListenAndServe(":8080", nil)


}

func webfortuner(w http.ResponseWriter, r *http.Request){
	rand.Seed(time.Now().UnixNano())
	fortunes := []string{"大吉","中吉","吉","凶"}
	result := fortunes[rand.Intn(len(fortunes))]
	fmt.Println("今の運勢",result)
	fmt.Fprintf(w, "今の運勢は %s です\n",result)
}
