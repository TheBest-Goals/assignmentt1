package library

import (
	"fmt"
	"errors"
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

func (l *Library) BorrowBook(id string, b Book) error{
	b, exists := l.books[id]
	if !exists{
		return fmt.Errorf("book with this id not found", id)
	}
	if b.IsBorrowed{
		return errors.New("book borrowed")
	}
	b.IsBorrowed = true
	l.books[id] = b
	return nil
}

func (l *Library) ReturnBook(id string) error{
	book, exists := l.books[id]
	if !exists{
		return fmt.Errorf("book not found", id)
	}
	if !book.IsBorrowed{
		return errors.New("book is not borrowed")
	}
	book.IsBorrowed = false
	l.books[id] = book
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	var avaible []Book
	for _, book := range l.books{
		if !book.IsBorrowed{
			avaible = append(avaible, book)
		}
	}
	return avaible
}

