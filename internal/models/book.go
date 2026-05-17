package models

import "time"

type Book struct {
	ID            string    `json:"id"`
	Title         string    `json:"title"`
	Author        string    `json:"author"`
	ISBN          string    `json:"isbn,omitempty"`
	Genre         string    `json:"genre,omitempty"`
	PublishedYear int       `json:"publishedYear,omitempty"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type BookInput struct {
	Title         string `json:"title" minLength:"1" doc:"Book title"`
	Author        string `json:"author" minLength:"1" doc:"Author name"`
	ISBN          string `json:"isbn,omitempty" doc:"ISBN (optional)"`
	Genre         string `json:"genre,omitempty" doc:"Genre (optional)"`
	PublishedYear int    `json:"publishedYear,omitempty" minimum:"1000" maximum:"2100" doc:"Year published"`
}
