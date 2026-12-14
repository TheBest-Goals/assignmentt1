package library

import (
	"fmt"
)
type Book struct {
	ID string
	Title string
	author string
	IsBorrowed bool
}
type Library struct{
	books map[string]Book
}

func NewLibrary() *Library{
	return &Library{
		books: make(map[string]Book),
	}
}

func (k *Library) AddBook(b Book) error{
	if _, exists := k.books[b.ID]; exists{
		return fmt.Errorf("book with this ID already exists", b.ID)
	}
	k.books[b.ID] = b
	return nil
}