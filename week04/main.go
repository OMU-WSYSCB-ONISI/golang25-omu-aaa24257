package main
import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	http.HandleFunc("/info", infoHandler)
	http.ListenAndServe(":8080", nil)
}

func infoHandler(w http.ResponseWriter, r *http.Request) {
	jst, _ := time.LoadLocation("Asia/Tokyo")
	now := time.Now().In(jst).Format("15:04:05")

	userAgent := r.Header.Get("User-Agent")

	fmt.Fprintf(w, "今の時刻は %s で、利用しているブラウザは %s ですね。", now, userAgent)
}


