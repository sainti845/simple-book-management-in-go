package store

import (
	"context"
	"sort"
	"sync"

	"learning_huma_framework/internal/models"
)

type MemoryRepository struct {
	mu    sync.RWMutex
	books map[string]models.Book
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		books: make(map[string]models.Book),
	}
}

func (r *MemoryRepository) Create(_ context.Context, book models.Book) (models.Book, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.books[book.ID] = book
	return book, nil
}

func (r *MemoryRepository) GetAll(_ context.Context) ([]models.Book, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]models.Book, 0, len(r.books))
	for _, book := range r.books {
		list = append(list, book)
	}

	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt.After(list[j].CreatedAt)
	})

	return list, nil
}

func (r *MemoryRepository) GetByID(_ context.Context, id string) (models.Book, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	book, ok := r.books[id]
	if !ok {
		return models.Book{}, ErrBookNotFound
	}
	return book, nil
}

func (r *MemoryRepository) Update(_ context.Context, id string, book models.Book) (models.Book, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.books[id]; !ok {
		return models.Book{}, ErrBookNotFound
	}

	r.books[id] = book
	return book, nil
}

func (r *MemoryRepository) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.books[id]; !ok {
		return ErrBookNotFound
	}

	delete(r.books, id)
	return nil
}
