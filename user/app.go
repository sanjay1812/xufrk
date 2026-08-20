package user

import (
	"errors"
	"fmt"
	"time"
)

type User struct {
	firstName string
	lastName  string
	createdAt time.Time
}

func New(fName, lName string) (*User, error) {
	if fName == "" || lName == "" {
		return nil, errors.New("firstname and lastname cannot be empty")
	}
	return &User{
		firstName: fName,
		lastName:  lName,
		createdAt: time.Now(),
	}, nil
}

func (u *User) PrintBio() {
	fmt.Printf("Welcome, %s %s!\n", u.firstName, u.lastName)
	fmt.Printf("Your account was created at %s\n", u.createdAt)
}
