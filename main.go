package main

import (
	"html/template"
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
		var user = getOrCreateUser(w, r)
		tmpl.Execute(w, user)
	})

	http.HandleFunc("POST /", func(w http.ResponseWriter, r *http.Request) {

		var user = getOrCreateUser(w, r)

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

func getOrCreateUser(w http.ResponseWriter, r *http.Request) *TodoPageData {

	var maybeUserId, err = r.Cookie("todo-user-id")
	var userId string
	if err != nil {
		userId = "abc123"
		http.SetCookie(w, &http.Cookie{Name: "todo-user-id", Value: userId})
	} else {
		userId = maybeUserId.Value
	}

	var maybeData, ok = data[userId]
	if ok {
		return maybeData
	} else {

		var newData = &TodoPageData{
			PageTitle: "My Todos",
			Todos:     []Todo{},
		}
		data[userId] = newData

		return newData
	}
}
