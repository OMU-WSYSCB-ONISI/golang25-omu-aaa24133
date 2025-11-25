package main

import ("fmt"
"net/http"
"time"
)

func main() {
	// Week 04: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 04 課題")

	// 以下に実装してください
	http.HandleFunc("/info",infoHandler)
	http.ListenAndServe(":8080",nil)
}

func infoHandler(w http.ResponseWriter, r *http.Request){
	now :=time.Now().Format("15:04:05")
	ua :=r.Header.Get("User-Agent")
	fmt.Println(":アクセス", now, ua)
	fmt.Fprintf(w,"今の時間は %s で、利用しているブラウザは「%s」です", now, ua)
}
