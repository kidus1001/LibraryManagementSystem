package controllers

import (
	"fmt"
	"librarymanagementsystem/concurrency"
	"librarymanagementsystem/models"
	"librarymanagementsystem/services"
	"time"
)

func StartApp() {
	library := services.LibraryConstructor()

	for {
		fmt.Println("... Welcome to the library management systemn ...")
		fmt.Println("\n1. To add a new book to the library.")
		fmt.Println("2. To remove a book from the library.")
		fmt.Println("3. To borrow a book. [For a member]")
		fmt.Println("4. To return a book. [For a member]")
		fmt.Println("5. To list all the available books in the library.")
		fmt.Println("6. To list all books borrowed by a member.")
		fmt.Println("7. Concurrency reservation simulator.")
		fmt.Println("8. Exit")
		var choice int
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			var book models.Book
			fmt.Print("Enter the ID of the book: ")
			fmt.Scanln(&book.ID)

			fmt.Print("Enter the Title of the book: ")
			fmt.Scanln(&book.Title)

			fmt.Print("Enter the Author of the book: ")
			fmt.Scanln(&book.Author)

			book.Status = "available"
			library.AddBook(book)

			for _, i := range library.AllMembers {
				fmt.Println(i.BorrowedBooks)
			}

		case 2:
			var bookID int
			fmt.Print("Enter the ID of the book: ")
			fmt.Scanln(&bookID)

			library.RemoveBook(bookID)

		case 3:
			var bookID, memberID int
			fmt.Print("Enter the ID of the book: ")
			fmt.Scanln(&bookID)

			fmt.Print("Enter the ID of the member: ")
			fmt.Scanln(&memberID)

			library.BorrowBook(bookID, memberID)

		case 4:
			var bookID, memberID int
			fmt.Print("Enter the ID of the book: ")
			fmt.Scanln(&bookID)

			fmt.Print("Enter the ID of the member: ")
			fmt.Scanln(&memberID)

			library.ReturnBook(bookID, memberID)

		case 5:
			var AvailableBooks []models.Book
			AvailableBooks = library.ListAvailableBooks()

			fmt.Println(AvailableBooks)

		case 6:
			var memberID int
			fmt.Print("Enter the ID of the member: ")
			fmt.Scanln(&memberID)

			var BorrowedBooks []models.Book
			BorrowedBooks = library.ListBorrowedBooks(memberID)

			fmt.Println(BorrowedBooks)

		case 7:
			reservationLib := &services.Library{
				AllBooks: map[int]models.Book{
					1: {ID: 1, Title: "Go_routine", Status: "available", Author: "Kidus"},
					2: {ID: 2, Title: "Mutex", Status: "available", Author: "Shimels"},
				},
				AllMembers: map[int]models.Member{
					1: {ID: 1, Name: "Abel"},
					2: {ID: 2, Name: "Yosef"},
				},
			}
			worker := concurrency.ReservationWorker{
				Library: reservationLib,
				Channel: make(chan concurrency.ReservationRequest, 10),
			}

			worker.Start(3)

			worker.Channel <- concurrency.ReservationRequest{BookID: 1, MemberID: 1}
			worker.Channel <- concurrency.ReservationRequest{BookID: 1, MemberID: 2}
			worker.Channel <- concurrency.ReservationRequest{BookID: 2, MemberID: 2}

			time.Sleep(7 * time.Second)
			worker.Stop()

		case 8:
			return
		}
	}
}
