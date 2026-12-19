package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sync"

	"github.com/go-chi/chi"
)

func main() {
	r := chi.NewRouter()

	r.HandleFunc("/", Health)
	r.Mount("/users/", HandelUsers())

	http.ListenAndServe(":8080", r)
}

// ========== Живой ли сервер ==============

func Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, "Server work")
}

// ================ Users 	================

// ================ Модели 	================

type RequestGetUsers struct {
	Id    *int    `json:"id,omitempty"`
	Name  *string `json:"name,omitempty"`
	Limit *int    `json:"limit"`
}

type RequestCreateUsers struct {
	Name string `json:"name"`
}
type RequestDeleteByIDUsers struct {
	ID int `json:"id"`
}
type RequestPutUsers struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}
type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	deleteAt bool
}

// =========  Стартовые значения ===========

var (
	userMu sync.Mutex
	Users  = []User{
		{ID: 0, Name: "Vasy"},
		{ID: 1, Name: "Pety"},
	}
	NextIdUsers = 2
)

// ============= Обработчики ===============

func HandelUsers() http.Handler {
	r := chi.NewRouter()

	r.Group(func(r chi.Router) {
		r.Get("/", getUsers)
		r.Post("/", postUser)
		r.Delete("/", deleteByID)
		r.Put("/", Put)
	})

	return r
}
func getUsers(w http.ResponseWriter, r *http.Request) {
	var req RequestGetUsers

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, 404, "Ошибка в запросе")
		return
	}

	// Валидация
	if req.Id != nil && *req.Id < 0 {
		writeError(w, 404, "Ошибка в 'ID' запроса ")
		return
	} else if req.Name != nil && *req.Name == "" {
		writeError(w, 404, "Ошибка в 'Name' запроса")
		return
	} else if req.Limit != nil && *req.Limit <= 0 {
		writeError(w, 404, "Ошибка в 'Limte' запроса")
		return
	}
	capacity := len(Users)
	if req.Limit != nil && *req.Limit < capacity {
		capacity = *req.Limit
	}

	result := make([]User, 0, len(Users))
	for _, u := range Users {
		if req.Id != nil && *req.Id != u.ID {
			continue
		}
		if req.Name != nil && *req.Name != u.Name {
			continue
		}
		if u.deleteAt == true {
			continue
		}
		result = append(result, u)

		if req.Limit != nil && *req.Limit <= len(result) {
			break
		}
	}

	writeJSON(w, 200, result)
}
func postUser(w http.ResponseWriter, r *http.Request) {
	var req RequestCreateUsers

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, 404, "Ошибка в запросе")
		return
	}

	if req.Name != "" && req.Name == "" {
		writeError(w, 404, "Ошибка в 'Name' запроса")
		return
	}

	userMu.Lock()
	defer userMu.Unlock()

	newUser := User{ID: NextIdUsers, Name: req.Name}
	Users = append(Users, newUser)
	NextIdUsers++
	writeJSON(w, 201, newUser)
}
func deleteByID(w http.ResponseWriter, r *http.Request) {
	var req RequestDeleteByIDUsers

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, 404, "Ошибка в запросе")
		return
	}

	// Валидация
	if req.ID != 0 && req.ID < 0 {
		writeError(w, 404, "Ошибка в 'ID' запроса ")
		return
	}

	userMu.Lock()
	defer userMu.Unlock()

	Id, err := FindByID(req.ID)
	if err != nil {
		writeError(w, 404, err.Error())
		return
	}
	Users[Id].deleteAt = true
	writeJSON(w, 410, "пользоватьтель удален")
}
func Put(w http.ResponseWriter, r *http.Request) {
	var req RequestPutUsers

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, 404, "Ошибка в запросе")
		return
	}

	// Валидация
	if req.ID != 0 && req.ID < 0 {
		writeError(w, 404, "Ошибка в 'ID' запроса ")
		return
	} else if req.Name != "" && req.Name == "" {
		writeError(w, 404, "Ошибка в 'Name' запроса")
		return
	}
	userMu.Lock()
	defer userMu.Unlock()

	Id, err := FindByID(req.ID)
	if err != nil {
		writeError(w, 404, err.Error())
		return
	}

	Users[Id].Name = req.Name
	writeJSON(w, 410, Users[Id])
}
func FindByID(id int) (int, error) {
	for i, u := range Users {
		if u.ID == id {
			return i, nil
		}
	}
	return -1, errors.New("id не найдено")
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
