package concurrency

import (
	"fmt"
	"librarymanagementsystem/services"
	"sync"
	"time"
)

type ReservationRequest struct {
	BookID   int
	MemberID int
}

type ReservationWorker struct {
	Library *services.Library
	Channel chan ReservationRequest
	wg      sync.WaitGroup
}

func (rw *ReservationWorker) Start(numWorkers int) {
	for i := 0; i < numWorkers; i++ {
		rw.wg.Add(1)
		go func(workerID int) {
			defer rw.wg.Done()
			for req := range rw.Channel {
				rw.handleReservation(req, workerID)
			}
		}(i)
	}
}

func (rw *ReservationWorker) Stop() {
	close(rw.Channel)
	rw.wg.Wait()
}

func (rw *ReservationWorker) handleReservation(req ReservationRequest, workerID int) {
	rw.Library.Mu.Lock()
	book, fine := rw.Library.AllBooks[req.BookID]

	if !fine {
		fmt.Println("Invalid Boook ID")
		rw.Library.Mu.Unlock()
		return
	}
	if book.Status == "borrowed" {
		fmt.Println("Book is already borrowed!")
		rw.Library.Mu.Unlock()
		return
	}
	if book.Status == "reserved" {
		fmt.Println("Book is already reserved")
		rw.Library.Mu.Unlock()
		return
	}
	book.Status = "reserved"
	rw.Library.AllBooks[req.BookID] = book
	rw.Library.Mu.Unlock()

	fmt.Println("Book reserved by workerID/ Title: ", workerID, book.Title)

	go func(bookID int, memberID int) {
		time.Sleep(5 * time.Second)
		rw.Library.Mu.Lock()
		defer rw.Library.Mu.Unlock()

		b := rw.Library.AllBooks[bookID]
		if b.Status == "reserved" {
			b.Status = "available"
			rw.Library.AllBooks[bookID] = b
			fmt.Printf("Reservation for '%s' by member %d auto-cancelled.\n", b.Title, memberID)
		}
	}(req.BookID, req.MemberID)
}
