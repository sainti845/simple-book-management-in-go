package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"learning_huma_framework/internal/models"
	"learning_huma_framework/internal/store"
	"learning_huma_framework/pkg/utils"
)

var ErrISBNExists = errors.New("book with this ISBN already exists")

type BookService struct {
	repo store.BookRepository
}

func NewBookService(repo store.BookRepository) *BookService {
	return &BookService{repo: repo}
}

func (s *BookService) Create(ctx context.Context, input models.BookInput) (models.Book, error) {
	if err := s.ensureISBNUnique(ctx, input.ISBN, ""); err != nil {
		return models.Book{}, err
	}

	now := time.Now().UTC()
	book := models.Book{
		ID:            utils.NewID(),
		Title:         strings.TrimSpace(input.Title),
		Author:        strings.TrimSpace(input.Author),
		ISBN:          strings.TrimSpace(input.ISBN),
		Genre:         strings.TrimSpace(input.Genre),
		PublishedYear: input.PublishedYear,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	return s.repo.Create(ctx, book)
}

func (s *BookService) GetAll(ctx context.Context) ([]models.Book, error) {
	return s.repo.GetAll(ctx)
}

func (s *BookService) GetByID(ctx context.Context, id string) (models.Book, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *BookService) Update(ctx context.Context, id string, input models.BookInput) (models.Book, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return models.Book{}, err
	}

	if err := s.ensureISBNUnique(ctx, input.ISBN, id); err != nil {
		return models.Book{}, err
	}

	existing.Title = strings.TrimSpace(input.Title)
	existing.Author = strings.TrimSpace(input.Author)
	existing.ISBN = strings.TrimSpace(input.ISBN)
	existing.Genre = strings.TrimSpace(input.Genre)
	existing.PublishedYear = input.PublishedYear
	existing.UpdatedAt = time.Now().UTC()

	return s.repo.Update(ctx, id, existing)
}

func (s *BookService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func (s *BookService) ensureISBNUnique(ctx context.Context, isbn string, excludeID string) error {
	isbn = strings.TrimSpace(isbn)
	if isbn == "" {
		return nil
	}

	books, err := s.repo.GetAll(ctx)
	if err != nil {
		return err
	}

	for _, book := range books {
		if book.ID == excludeID {
			continue
		}
		if strings.EqualFold(book.ISBN, isbn) {
			return ErrISBNExists
		}
	}
	return nil
}
