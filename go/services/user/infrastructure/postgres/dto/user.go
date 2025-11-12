package dto

type User struct {
	ID        string `db:"id"`
	Username  string `db:"username"`
	Email     string `db:"email"`
	Bio       string `db:"bio"`
	CreatedAt int64  `db:"created_at"`
	UpdatedAt int64  `db:"updated_at"`
	DeletedAt int64  `db:"deleted_at"`
}

type Users []*User

func (u *User) FieldNames() []string {
	return []string{"ID", "Username", "Email", "Bio"}
}

func (u *User) FieldValues() []any {
	return []any{u.ID, u.Username, u.Email, u.Bio}
}

func (u *User) MetaFieldNames() []string {
	return []string{"CreatedAt", "UpdatedAt", "DeletedAt"}
}
