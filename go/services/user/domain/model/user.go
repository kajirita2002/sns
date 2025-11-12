package model

import (
	"github.com/kajirita2002/sns/go/pkg/errcode"
)

type User struct {
	ID        UserID
	Username  Username
	Email     Email
	Bio       Bio
	CreatedAt int64
	UpdatedAt int64
}

type Users []*User

func NewUser(username, email, bio string) (*User, error) {
	usernameValue, err := NewUsername(username)
	if err != nil {
		return nil, errcode.New(err)
	}

	emailValue, err := NewEmail(email)
	if err != nil {
		return nil, errcode.New(err)
	}

	bioValue, err := NewBio(bio)
	if err != nil {
		return nil, errcode.New(err)
	}

	return &User{
		Username: usernameValue,
		Email:    emailValue,
		Bio:      bioValue,
	}, nil
}

func (u *User) Update(username, email, bio string) (*User, error) {
	usernameValue, err := NewUsername(username)
	if err != nil {
		return nil, errcode.New(err)
	}

	emailValue, err := NewEmail(email)
	if err != nil {
		return nil, errcode.New(err)
	}

	bioValue, err := NewBio(bio)
	if err != nil {
		return nil, errcode.New(err)
	}

	return &User{
		ID:        u.ID,
		Username:  usernameValue,
		Email:     emailValue,
		Bio:       bioValue,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}, nil
}

func (u *User) GetID() string {
	if u.ID.IsEmpty() {
		return ""
	}
	return u.ID.String()
}

func (u *User) GetUsername() string {
	return u.Username.String()
}

func (u *User) GetEmail() string {
	return u.Email.String()
}

func (u *User) GetBio() string {
	return u.Bio.String()
}
