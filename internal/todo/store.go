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

func (s *Store) AddTodo(title string, complete bool)Todo{
	s.mu.Lock()
	defer s.mu.Unlock()

	var t = Todo{
		ID:s.nextID,
		Title: title,
		Complete: complete,
	}

	s.nextID++

	s.todos = append(s.todos, t)
	return t
} 

func (s *Store) All() []Todo{
	s.mu.Lock()
	defer s.mu.Unlock()

	return append([]Todo{}, s.todos...)
}