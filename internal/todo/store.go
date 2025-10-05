package todo

import "sync"

type Store struct {
	mu sync.Mutex
	todos []Todo
	nextID int
}

func NewStore() *Store{
	return & Store{
		todos: []Todo{},
		nextID: 1,
	}
}

