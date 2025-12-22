package domain

import "github.com/google/uuid"

type User struct {
	Id              uuid.UUID
	FirstName       string
	MiddleName      string
	ParentalSurname string
	MaternalSurname string
	Password        string
	Email           string
	Role            string
}
