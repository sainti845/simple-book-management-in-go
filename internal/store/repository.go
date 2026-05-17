package store

import (
	"context"
	"errors"

	"learning_huma_framework/internal/models"
)

var ErrBookNotFound = errors.New("book not found")

type BookRepository interface {
	Create(ctx context.Context, book models.Book) (models.Book, error)
	GetAll(ctx context.Context) ([]models.Book, error)
	GetByID(ctx context.Context, id string) (models.Book, error)
	Update(ctx context.Context, id string, book models.Book) (models.Book, error)
	Delete(ctx context.Context, id string) error
}
