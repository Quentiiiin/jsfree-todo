package main

import (
	"crypto/rand"
	"encoding/base64"
	"html/template"
	"io"
	"net/http"
	"strconv"
)

type Todo struct {
	Title string
	Done  bool
}

type TodoPageData struct {
	PageTitle string
	Todos     []Todo
}

var data = make(map[string]*TodoPageData)

func main() {
	tmpl := template.Must(template.ParseFiles("layout.html"))

	http.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		var user, uErr = getOrCreateUser(w, r)
		if uErr != nil {
			w.WriteHeader(500)
			return
		}
		tmpl.Execute(w, user)
	})

	http.HandleFunc("POST /", func(w http.ResponseWriter, r *http.Request) {

		var user, uErr = getOrCreateUser(w, r)
		if uErr != nil {
			w.WriteHeader(500)
			return
		}

		r.ParseForm()

		var index = r.FormValue("todo-index")
		var newTodo = r.FormValue("new-todo")
		num, err := strconv.Atoi(index)
		if err == nil && num > -1 && len(user.Todos) > num {
			user.Todos[num].Done = !user.Todos[num].Done
		}

		if len(newTodo) > 0 {
			user.Todos = append(user.Todos, Todo{Title: newTodo, Done: false})
		}

		w.Header().Set("Location", "/")
		w.WriteHeader(http.StatusFound)
	})
	http.ListenAndServe(":80", nil)
}

func getOrCreateUser(w http.ResponseWriter, r *http.Request) (*TodoPageData, error) {

	var maybeUserId, err = r.Cookie("todo-user-id")
	var userId string
	if err != nil {
		var maybeNewId, gErr = generateId(32)
		if gErr != nil {
			return nil, gErr
		}
		userId = maybeNewId
		http.SetCookie(w, &http.Cookie{Name: "todo-user-id", Value: userId})
	} else {
		userId = maybeUserId.Value
	}

	var maybeData, ok = data[userId]
	if ok {
		return maybeData, nil
	} else {

		var newData = &TodoPageData{
			PageTitle: "My Todos",
			Todos:     []Todo{},
		}
		data[userId] = newData

		return newData, nil
	}
}

func generateId(n int) (string, error) {
	b := make([]byte, n)
	_, err := io.ReadFull(rand.Reader, b)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}
