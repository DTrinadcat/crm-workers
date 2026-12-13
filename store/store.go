package store

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/google/uuid"
)

var ErrMessageNotFindID = errors.New("ID not find")
var ErrWorkerAlreadyExists = errors.New("Workers already exists")
var ErrUnidentifiedAdding = errors.New("Unidentified creation error")
var ErrUnidentifiedGetting = errors.New("Unidentified getting error")
var ErrUnidentifiedDeleting = errors.New("Unidentified deleting error")
var ErrUnidentifiedUpdating = errors.New("Unidentified updating error")

type Worker struct {
	ID               uuid.UUID `json:"id"`
	Name             string    `json:"name"`
	Surname          string    `json:"surname"`
	Role             string    `json:"role"`
	Office           string    `json:"office"`
	Number           string    `json:"number"`
	AdditionalNumber string    `json:"additional_number"`
	Email            string    `json:"email"`
	Address          string    `json:"address"`
	IsAdmin          bool      `json:"is_admin"`
	Salary           int       `json:"salary"`
}

func (w *Worker) Validate() error {

	// emptiness check
	createEmptyError := func(field string) error {
		return errors.New(fmt.Sprint("Empty field:", field))
	}

	if strings.TrimSpace(w.Name) == "" {
		return createEmptyError("name")
	}
	if strings.TrimSpace(w.Surname) == "" {
		return createEmptyError("surname")
	}
	if strings.TrimSpace(w.Role) == "" {
		return createEmptyError("role")
	}
	if strings.TrimSpace(w.Office) == "" {
		return createEmptyError("office")
	}
	if strings.TrimSpace(w.Number) == "" {
		return createEmptyError("number")
	}
	if strings.TrimSpace(w.Email) == "" {
		return createEmptyError("email")
	}
	if strings.TrimSpace(w.Address) == "" {
		return createEmptyError("address")
	}

	// email validity check
	addr, err := mail.ParseAddress(w.Email)

	if err != nil || w.Email != addr.Address {
		return errors.New("Invalid Email")
	}

	// negative salary check

	if w.Salary < 0 {
		return errors.New("Salary can not be negative")
	}

	return nil
}

type Store interface {
	GetWorkerByID(ctx context.Context, id uuid.UUID) (Worker, error)
	AddWorker(ctx context.Context, worker Worker) error
	DeleteWorker(ctx context.Context, id uuid.UUID) error
	UpdateWorker(ctx context.Context, worker Worker) error
	GetAllWorkers(ctx context.Context) ([]Worker, error)
}
