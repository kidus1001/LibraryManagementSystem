package services

import (
	"errors"
	"fmt"
	"librarymanagementsystem/models"
)

type LibraryManager interface {
	AddBook(book models.Book)
	RemoveBook(bookID models.Book)
	BorrowedBook(bookId int, memberID int) error
	ReturnBook(bookID int, memberID int) error
	ListAvailableBooks() []models.Book
	ListBorrowedBooks(memberID int) []models.Book
}

type Library struct {
	AllBooks   map[int]models.Book
	AllMembers map[int]models.Member
}

func LibraryConstructor() *Library {
	var lib Library
	lib.AllBooks = make(map[int]models.Book)
	lib.AllMembers = make(map[int]models.Member)

	var member models.Member
	member.ID = 1
	member.Name = "Kidus"

	lib.AllMembers[1] = member

	return &lib
}

func IDCheckerToAddBook(id1 int, lib *Library) bool {
	for _, i := range lib.AllBooks {
		if i.ID == id1 {
			return false
		}
	}
	return true
}

func (l *Library) AddBook(book models.Book) {
	if IDCheckerToAddBook(book.ID, l) {
		l.AllBooks[book.ID] = book
	} else {
		fmt.Println("Can't add a new book as the book is not in the library!")
	}
}

func IDCheckerToRemoveBook(bookID int, lib *Library) bool {
	for _, i := range lib.AllBooks {
		if i.ID == bookID {
			return true
		}
	}
	return false
}

func (l *Library) RemoveBook(bookID int) {
	if IDCheckerToRemoveBook(bookID, l) {
		delete(l.AllBooks, bookID) // delete(mapName, key)
	}
}

func checkMemberIDToBorrow(memberID int, lib *Library) bool {
	for _, i := range lib.AllMembers {
		if i.ID == memberID {
			return true
		}
	}
	return false
}

func (l *Library) BorrowBook(bookID int, memberID int) error {
	if IDCheckerToAddBook(bookID, l) && l.AllBooks[bookID].Status == "available" && checkMemberIDToBorrow(memberID, l) {
		book := l.AllBooks[bookID]
		book.Status = "borrowed"
		l.AllBooks[bookID] = book

		member := l.AllMembers[memberID]
		member.BorrowedBooks = append(member.BorrowedBooks, book)

		return errors.New("successfully borrowed")
	}
	return errors.New("check for the ID")
}

func remove(slice []models.Book, book models.Book) []models.Book {
	for i, v := range slice {
		if v == book {
			return append(slice[:i], slice[i+1:]...)
		}
	}
	return slice
}

func (l *Library) ReturnBook(bookID int, memberID int) error {
	if IDCheckerToAddBook(bookID, l) && checkMemberIDToBorrow(memberID, l) && l.AllBooks[bookID].Status == "borrowed" {
		book := l.AllBooks[bookID]
		member := l.AllMembers[memberID]

		newSlice := remove(member.BorrowedBooks, book)
		member.BorrowedBooks = newSlice

		book.Status = "available"
		l.AllBooks[bookID] = book

		return errors.New("Success")
	}
	return errors.New("Failure")
}

func (l *Library) ListAvailableBooks() []models.Book {
	var AvailableBooks []models.Book
	for _, i := range l.AllBooks {
		AvailableBooks = append(AvailableBooks, i)
	}

	if len(AvailableBooks) == 0 {
		fmt.Println("No books to list.")
	}
	return AvailableBooks
}

func (l *Library) ListBorrowedBooks(memberID int) []models.Book {
	check := checkMemberIDToBorrow(memberID, l)
	if !check {
		fmt.Println("No member with the given ID")
		return []models.Book{}
	}

	BorrowedBooks := l.AllMembers[memberID].BorrowedBooks

	if len(BorrowedBooks) == 0 {
		fmt.Println("No borrowed books to list here!")
	}
	return BorrowedBooks
}
