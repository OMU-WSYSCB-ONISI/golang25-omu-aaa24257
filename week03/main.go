package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

func main() {
	http.HandleFunc("/webfortune", webfortune)
	http.ListenAndServe(":8080", nil)
}

func webfortune(w http.ResponseWriter, r *http.Request) {
	fortunes := []string{"大吉", "中吉", "吉","小吉", "凶"}
	seed := time.Now().UnixNano()
	rnd := rand.New(rand.NewSource(seed))
	result := fortunes[rnd.Intn(len(fortunes))]
	fmt.Fprintf(w, "今の運勢は %s です！", result)
}


