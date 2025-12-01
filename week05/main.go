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
		http.HandleFunc("/hello", hellohandler)
        http.HandleFunc("/enq", enqhandler)
		http.HandleFunc("/fdump", fdump)
        http.HandleFunc("/cal00", cal00handler)
        http.HandleFunc("/cal01", calpmhandler)
        http.HandleFunc("/sum", sumhandler)
		http.HandleFunc("/bmi", bmihandler)
		http.HandleFunc("/cal02", cal02Handler)
		http.HandleFunc("/avgdist", avgdistHandler)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func hellohandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "こんにちは from Codespace !")
}

func fdump(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	// フォームはマップとして利用でき以下で内容を確認できる．
	for k, v := range r.Form {
		fmt.Printf("%v : %v\n", k, v)
	}
}

func enqhandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	// r.FormValue("name")として，フォーム中name欄の値を得る
	fmt.Fprintln(w, r.FormValue("name")+"さん，ご協力ありがとうございます.\n年齢は"+r.FormValue("age")+"で，性別は"+r.FormValue("gend")+"で，出身地は"+r.FormValue("birthplace")+"ですね")
}

func cal00handler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	price, _ := strconv.Atoi(r.FormValue("price"))
	num, _ := strconv.Atoi(r.FormValue("num"))
	fmt.Fprint(w, "合計金額は ")
	fmt.Fprintln(w, price*num)
}

func calpmhandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	x, _ := strconv.Atoi(r.FormValue("x"))
	y, _ := strconv.Atoi(r.FormValue("y"))
	switch r.FormValue("cal0") {
	case "+":
		fmt.Fprintln(w, x+y)
	case "-":
		fmt.Fprintln(w, x-y)
	}
}

func sumhandler(w http.ResponseWriter, r *http.Request) {
	var sum, tt int
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	tokuten := strings.Split(r.FormValue("dd"), ",")
	fmt.Println(tokuten)
	for i := range tokuten {
		tt, _ = strconv.Atoi(tokuten[i])
		sum += tt
	}
	fmt.Fprintln(w, sum)
	fmt.Println(sum)
}

func bmihandler(w http.ResponseWriter, r *http.Request) {
    if err := r.ParseForm(); err != nil {
        fmt.Println("errorだよ")
    }

    weight, _ := strconv.Atoi(r.FormValue("weight"))
    height, _ := strconv.Atoi(r.FormValue("height"))

    h := float64(height) / 100.0

    bmi := float64(weight) / (h * h)

	fmt.Fprint(w, 	"あなたのBMI値は ")
	fmt.Fprintf(w, "%.2f", bmi)
	fmt.Fprint(w,"です。")
}
func cal02Handler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	x, _ := strconv.Atoi(r.FormValue("x"))
	y, _ := strconv.Atoi(r.FormValue("y"))
	switch r.FormValue("cal0") {
	case "+":
		fmt.Fprintln(w, x+y)
	case "-":
		fmt.Fprintln(w, x-y)
    case "*":
		fmt.Fprintln(w, x*y)
	case "/":
		result :=float64(x)/float64(y)
		fmt.Fprintf(w, "%.2f", result)
	}
}

func avgdistHandler(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "text/plain; charset=utf-8")  // プレーンテキストに設定

    if err := r.ParseForm(); err != nil {
        fmt.Println("errorだよ")
    }


if err := r.ParseForm(); err != nil {
        fmt.Println("errorだよ")
    }

    input := r.FormValue("scores") // 入力文字列
    scoresStr := strings.Split(input, ",")
    var scores []int
    var sum int

    // 得点読み込み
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

    // 平均値
    avg := float64(sum) / float64(len(scores))

    // 分布配列
    dist := make([]int, 11)
    for _, v := range scores {
        idx := v / 10
        if v == 100 {
            idx = 10
        }
        dist[idx]++
    }

    // 出力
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
