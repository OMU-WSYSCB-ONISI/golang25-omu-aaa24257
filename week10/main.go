package main

import (
	"encoding/json"
	"html/template"
	"net/http"
	"os"
)

type Memo struct {
	ID   int
	Text string
}

var (
	memos    []Memo
	dataFile = "memos.json"

	listTmpl = template.Must(template.New("list").Parse(`
<html>
<body>
<h2>メモ一覧</h2>
<ul>
{{range .}}
  <li>No.{{.ID}} : {{.Text}}</li>
{{end}}
</ul>
<a href="/memo">新規メモ作成</a>
</body>
</html>
`))

	memoTmpl = template.Must(template.New("memo").Parse(`
<html>
<body>
<h2>メモ作成</h2>
<form method="post" action="/save">
  <textarea name="text" rows="5" cols="40"></textarea><br>
  <input type="submit" value="保存">
</form>
<a href="/list">一覧へ</a>
</body>
</html>
`))
)

func main() {
	loadMemos()

	http.HandleFunc("/list", listHandler)
	http.HandleFunc("/memo", memoHandler)
	http.HandleFunc("/save", saveHandler)

	http.ListenAndServe(":8080", nil)
}


func loadMemos() {
	data, err := os.ReadFile(dataFile)
	if err == nil {
		json.Unmarshal(data, &memos)
	}
}


func saveMemos() {
	data, _ := json.MarshalIndent(memos, "", "  ")
	os.WriteFile(dataFile, data, 0644)
}

func listHandler(w http.ResponseWriter, r *http.Request) {
	listTmpl.Execute(w, memos)
}
func memoHandler(w http.ResponseWriter, r *http.Request) {
	memoTmpl.Execute(w, nil)
}

func saveHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	text := r.FormValue("text")

	memos = append(memos, Memo{
		ID:   len(memos) + 1,
		Text: text,
	})

	saveMemos()
	http.Redirect(w, r, "/list", http.StatusFound)
}
