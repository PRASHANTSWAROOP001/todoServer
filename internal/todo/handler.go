package todo

import (
	"encoding/json"
	"net/http"
)

type Handler struct {
	store *Store
}

func NewHandler() *Handler{
	return &Handler{
		store: NewStore(),
	}
}

func (h *Handler) HandleTodos(w http.ResponseWriter, r *http.Request){
	switch r.Method{
	case http.MethodGet:
		h.getTodos(w,r)
	case http.MethodPost:
		h.createTodos(w,r)
	default:
		http.Error(w, "method not allowed", http.StatusBadRequest)		
		
	}
}

func (h *Handler) getTodos(w http.ResponseWriter, r *http.Request){
	todos := h.store.All()

	writeJSON(w, todos, http.StatusOK)
}

func (h *Handler)createTodos(w http.ResponseWriter, r *http.Request){
	var input struct{
		Title string `json:"title"`
		Complete bool `json:"complete"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil{
		http.Error(w, "invalid body", http.StatusBadRequest)
		return;
	}

	if input.Title == ""{
		http.Error(w,"title required", http.StatusBadRequest)
		return;
	}

	todo := h.store.AddTodo(input.Title, input.Complete)

	writeJSON(w, todo, http.StatusAccepted)
	
}


// writeJson writes the given data as JSON to the http.ResponseWriter with the specified status code.
func writeJSON(w http.ResponseWriter, v any, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}