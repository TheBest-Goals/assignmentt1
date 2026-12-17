package library

import (
	"fmt"
	"errors"
	"bufio"
	"os"
)
type Book struct {
	ID string
	Title string
	Author string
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
		return fmt.Errorf("book with this ID %s already exists", b.ID)
	}
	k.books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error{
	b, exists := l.books[id]
	if !exists{
		return fmt.Errorf("book with this ID %s not found", id)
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
		return fmt.Errorf("book with ID %s not found", id)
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


func RunMenu(lib *Library) {
	reader := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n1. Add book  2. Borrow  3. Return  4. List available  0. Back")
		fmt.Print("> ")
		reader.Scan()
		choice := reader.Text()

		switch choice {
		case "1":
			fmt.Print("ID: ")
			reader.Scan()
			id := reader.Text()

			fmt.Print("Title: ")
			reader.Scan()
			title := reader.Text()

			fmt.Print("Author: ")
			reader.Scan()
			author := reader.Text()

			err := lib.AddBook(Book{ID: id, Title: title, Author: author})
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}

		case "2":
			fmt.Print("ID: ")
			reader.Scan()
			id := reader.Text()

			err := lib.BorrowBook(id)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}

		case "3":
			fmt.Print("ID: ")
			reader.Scan()
			id := reader.Text()

			if err := lib.ReturnBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}

		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
				continue
			}
			for _, b := range books {
				fmt.Println(b.ID, b.Title, b.Author)
			}

		case "0":
			return
		}
	}
}
