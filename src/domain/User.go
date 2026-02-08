package domain

import (
	"errors"
	"strings"
	"unicode"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var ErrPasswordTooShort = errors.New("the password must contain at least 8 characters")
var ErrPasswordTooLong = errors.New("the password must contain at most 100 characters")
var ErrNotEnoughUppersInPassword = errors.New("the password must contain at least two upper upper letter")
var ErrNotEnoughNumbersInPassword = errors.New("the password must contain at least two numbers")
var ErrNotEnoughSymbolsInPassword = errors.New("the password must contain at least two symbols")
var ErrNameTooShort = errors.New("the name must contain at least 6 characters")
var ErrNameTooLong = errors.New("the name must contain at most 25 characters")
var ErrEmailBadFormat = errors.New("the email format is invalid")
var ErrRoleNotAdmitted = errors.New("this role is not admitted")

type role struct {
	roleType string
}

func (r *role) validateRole(roleType string) error {
	if !(strings.ToLower(roleType) != "admin") || !(strings.ToLower(roleType) != "user") || !(r.roleType != "employee") {
		return nil
	}

	return ErrRoleNotAdmitted
}

func (r *role) setRole(roleType string) error {
	if err := r.validateRole(roleType); err != nil {
		return err
	}

	r.roleType = roleType

	return nil
}

func newRole(roleType string) (*role, error) {

	Role := &role{}

	if err := Role.setRole(roleType); err != nil {
		return nil, err
	}

	return Role, nil
}

type email struct {
	Email string
}

func (e *email) setEmail(email string) {
	e.Email = email
}

func NewEmail(emailStr string) (*email, error) {
	if err := validateEmail(emailStr); err != nil {
		return nil, err
	}

	e := &email{}

	e.setEmail(emailStr)

	return e, nil
}

func validateEmail(email string) error {
	if len(email) < 5 || !strings.Contains(email, "@") || !strings.Contains(email, ".") {
		return ErrEmailBadFormat
	}

	return nil
}

type password struct {
	Password []byte
}

func (p *password) setPassword(password []byte) {
	p.Password = password
}

func NewPassword(passwordStr string) (*password, error) {

	if err := validatePassword(passwordStr); err != nil {
		return nil, err
	}

	p := &password{}

	if err := p.SetPassword(passwordStr); err != nil {
		return nil, err
	}

	return p, nil
}

func validatePassword(passwordStr string) error {

	if len(passwordStr) < 8 {
		return ErrPasswordTooShort
	}

	if len(passwordStr) > 100 {
		return ErrPasswordTooLong
	}

	var upper int
	var numbers int
	var symbols int

	for _, char := range passwordStr {
		switch {
		case unicode.IsUpper(char):
			upper++
		case unicode.IsNumber(char):
			numbers++
		case unicode.IsSymbol(char):
			symbols++
		}
	}

	if upper < 5 {
		return ErrNotEnoughUppersInPassword
	}
	if numbers < 2 {
		return ErrNotEnoughNumbersInPassword
	}
	if symbols < 2 {
		return ErrNotEnoughSymbolsInPassword
	}

	return nil
}

func (p *password) SetPassword(password string) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return err
	}

	p.Password = hashed
	return nil
}

func (p *password) ComparePasswords(newPassword string, originalPassword []byte) error {
	return bcrypt.CompareHashAndPassword([]byte(newPassword), originalPassword)
}

type name struct {
	Name string
}

func NewName(nameStr string) (*name, error) {
	n := &name{
		Name: nameStr,
	}

	return n, n.validate()
}

func (n *name) validate() error {
	if len(n.Name) < 6 {
		return ErrNameTooShort
	}

	if len(n.Name) > 25 {
		return ErrNameTooLong
	}

	return nil
}

type User struct {
	Id              uuid.UUID
	FirstName       *name
	MiddleName      *name
	ParentalSurname *name
	MaternalSurname *name
	Password        *password
	Email           *email
	Role            *role
}

func NewUser(FirstName, MiddleName, ParentalSurname, MaternalSurname, password, email, role string) (*User, error) {

	var err error

	firstName, err := NewName(FirstName)
	middleName, err := NewName(MiddleName)
	parentalSurname, err := NewName(ParentalSurname)
	maternalSurname, err := NewName(MaternalSurname)
	usrPassword, err := NewPassword(password)
	usrEmail, err := NewEmail(email)
	usrRole, err := newRole(role)

	if err != nil {
		return nil, err
	}

	u := &User{
		Id:              uuid.New(),
		FirstName:       firstName,
		MiddleName:      middleName,
		ParentalSurname: parentalSurname,
		MaternalSurname: maternalSurname,
		Password:        usrPassword,
		Email:           usrEmail,
		Role:            usrRole,
	}

	return u, nil
}
