package model

import "github.com/kajirita2002/sns/go/pkg/errcode"

type Post struct {
	ID        PostID
	Title     Title
	Body      Body
	CreatedAt int64
	UpdatedAt int64
}

type Posts []*Post

func NewPost(title, body string) (*Post, error) {
	titleValue, err := NewTitle(title)
	if err != nil {
		return nil, err
	}

	bodyValue, err := NewBody(body)
	if err != nil {
		return nil, err
	}

	return &Post{
		Title: titleValue,
		Body:  bodyValue,
	}, nil
}

func (p *Post) Update(title, body string) (*Post, error) {
	titleValue, err := NewTitle(title)
	if err != nil {
		return nil, err
	}

	bodyValue, err := NewBody(body)
	if err != nil {
		return nil, err
	}

	return &Post{
		ID:        p.ID,
		Title:     titleValue,
		Body:      bodyValue,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}, nil
}

func (p *Post) WithID(id string) (*Post, error) {
	postID, err := NewPostID(id)
	if err != nil {
		return nil, errcode.New(err)
	}
	p.ID = postID
	return p, nil
}

func (p *Post) GetID() string {
	if p.ID.IsEmpty() {
		return ""
	}
	return p.ID.String()
}

func (p *Post) GetTitle() string {
	return p.Title.String()
}

func (p *Post) GetBody() string {
	return p.Body.String()
}
