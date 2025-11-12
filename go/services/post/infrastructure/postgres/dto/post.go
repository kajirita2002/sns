package dto

type Post struct {
	ID        string
	Title     string
	Body      string
	CreatedAt int64
	UpdatedAt int64
	DeletedAt int64
}

type Posts []*Post

func (p *Post) FieldNames() []string {
	return []string{"ID", "Title", "Body"}
}

func (p *Post) FieldValues() []any {
	return []any{p.ID, p.Title, p.Body}
}

func (p *Post) MetaFieldNames() []string {
	return []string{"CreatedAt", "UpdatedAt", "DeletedAt"}
}
