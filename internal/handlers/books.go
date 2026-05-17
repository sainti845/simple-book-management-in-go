package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"learning_huma_framework/internal/models"
	"learning_huma_framework/internal/service"
	"learning_huma_framework/internal/store"
)

type BookService interface {
	Create(ctx context.Context, input models.BookInput) (models.Book, error)
	GetAll(ctx context.Context) ([]models.Book, error)
	GetByID(ctx context.Context, id string) (models.Book, error)
	Update(ctx context.Context, id string, input models.BookInput) (models.Book, error)
	Delete(ctx context.Context, id string) error
}

type bookOutput struct {
	Body struct {
		Book models.Book `json:"book"`
	}
}

type bookListOutput struct {
	Body struct {
		Books []models.Book `json:"books"`
		Total int           `json:"total"`
	}
}

type deleteOutput struct {
	Body struct {
		Message string `json:"message"`
	}
}

func RegisterBookRoutes(api huma.API, bookService BookService) {
	huma.Register(api, huma.Operation{
		OperationID:   "create-book",
		Method:        http.MethodPost,
		Path:          "/books",
		Summary:       "Add a new book",
		Description:   "Create a book entry in the in-memory store",
		DefaultStatus: http.StatusCreated,
		Tags:          []string{"books"},
	}, func(ctx context.Context, input *struct {
		Body models.BookInput
	}) (*bookOutput, error) {
		book, err := bookService.Create(ctx, input.Body)
		if err != nil {
			return nil, mapServiceError(err)
		}
		return &bookOutput{Body: struct {
			Book models.Book `json:"book"`
		}{Book: book}}, nil
	})

	huma.Get(api, "/books", func(ctx context.Context, _ *struct{}) (*bookListOutput, error) {
		books, err := bookService.GetAll(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to list books", err)
		}
		if books == nil {
			books = []models.Book{}
		}
		out := &bookListOutput{}
		out.Body.Books = books
		out.Body.Total = len(books)
		return out, nil
	}, func(o *huma.Operation) {
		o.OperationID = "list-books"
		o.Summary = "List all books"
		o.Tags = []string{"books"}
	})

	huma.Get(api, "/books/{id}", func(ctx context.Context, input *struct {
		ID string `path:"id" doc:"Book ID"`
	}) (*bookOutput, error) {
		book, err := bookService.GetByID(ctx, input.ID)
		if err != nil {
			return nil, mapServiceError(err)
		}
		return &bookOutput{Body: struct {
			Book models.Book `json:"book"`
		}{Book: book}}, nil
	}, func(o *huma.Operation) {
		o.OperationID = "get-book"
		o.Summary = "Get one book"
		o.Tags = []string{"books"}
	})

	huma.Put(api, "/books/{id}", func(ctx context.Context, input *struct {
		ID   string `path:"id" doc:"Book ID"`
		Body models.BookInput
	}) (*bookOutput, error) {
		book, err := bookService.Update(ctx, input.ID, input.Body)
		if err != nil {
			return nil, mapServiceError(err)
		}
		return &bookOutput{Body: struct {
			Book models.Book `json:"book"`
		}{Book: book}}, nil
	}, func(o *huma.Operation) {
		o.OperationID = "update-book"
		o.Summary = "Update a book"
		o.Tags = []string{"books"}
	})

	huma.Delete(api, "/books/{id}", func(ctx context.Context, input *struct {
		ID string `path:"id" doc:"Book ID"`
	}) (*deleteOutput, error) {
		if err := bookService.Delete(ctx, input.ID); err != nil {
			return nil, mapServiceError(err)
		}
		return &deleteOutput{Body: struct {
			Message string `json:"message"`
		}{Message: "book deleted"}}, nil
	}, func(o *huma.Operation) {
		o.OperationID = "delete-book"
		o.Summary = "Delete a book"
		o.Tags = []string{"books"}
	})
}

func mapServiceError(err error) error {
	if errors.Is(err, store.ErrBookNotFound) {
		return huma.Error404NotFound("book not found")
	}
	if errors.Is(err, service.ErrISBNExists) {
		return huma.Error409Conflict("book with this ISBN already exists")
	}
	return huma.Error500InternalServerError("unexpected error", err)
}

// Ensure BookService implements the local interface.
var _ BookService = (*service.BookService)(nil)
