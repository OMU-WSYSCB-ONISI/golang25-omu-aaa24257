package main

import (
	"fmt"
	"net/http"
	"runtime"
	"strconv"
	"strings"
)

func main() {
	fmt.Printf("Go version: %s\n", runtime.Version())
http.Handle("/", http.FileServer(http.Dir("public/")))

	http.HandleFunc("/avgdist", avgdistHandler)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func avgdistHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}

	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}

	input := r.FormValue("scores")
	scoresStr := strings.Split(input, ",")
	var scores []int
	var sum int

	for _, s := range scoresStr {
		v, err := strconv.Atoi(strings.TrimSpace(s))
		if err == nil && v >= 0 && v <= 100 {
			scores = append(scores, v)
			sum += v
		}
	}

	if len(scores) == 0 {
		fmt.Fprintln(w, "有効な得点が入力されていません。0〜100の数字を入力してください。")
		return
	}

	avg := float64(sum) / float64(len(scores))

	dist := make([]int, 11)
	for _, v := range scores {
		idx := v / 10
		if v == 100 {
			idx = 10
		}
		dist[idx]++
	}

	fmt.Fprintf(w, "入力された得点：%s\n\n", input)
	fmt.Fprintf(w, "平均点：%.2f\n\n", avg)
	fmt.Fprintln(w, "得点分布（10点ごと）：")

	labels := []string{
		" 0〜 9: ", "10〜19: ", "20〜29: ", "30〜39: ", "40〜49: ",
		"50〜59: ", "60〜69: ", "70〜79: ", "80〜89: ", "90〜99: ", "100:    ",
	}

	for i := 0; i < 11; i++ {
		fmt.Fprintf(w, "%s %d\n", labels[i], dist[i])
	}
}
