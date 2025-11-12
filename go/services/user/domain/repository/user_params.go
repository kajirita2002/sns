package repository

import "github.com/kajirita2002/sns/go/services/user/domain/model"

type UserParams struct {
	PageSize  int
	PageToken string
	Filter    string
	OrderBy   string
	Username  model.Username
	Email     model.Email
}

type UserParamsBuilder struct {
	params *UserParams
}

func NewUserParamsBuilder() *UserParamsBuilder {
	return &UserParamsBuilder{
		params: &UserParams{
			PageSize:  10,
			PageToken: "",
			Filter:    "",
			OrderBy:   "created_at DESC",
			Username:  "",
			Email:     "",
		},
	}
}

func (b *UserParamsBuilder) WithPageSize(pageSize int) *UserParamsBuilder {
	if pageSize > 0 {
		b.params.PageSize = pageSize
	}
	return b
}

func (b *UserParamsBuilder) WithPageToken(pageToken string) *UserParamsBuilder {
	if pageToken != "" {
		b.params.PageToken = pageToken
	}
	return b
}

func (b *UserParamsBuilder) WithFilter(filter string) *UserParamsBuilder {
	if filter != "" {
		b.params.Filter = filter
	}
	return b
}

func (b *UserParamsBuilder) WithUsername(username model.Username) *UserParamsBuilder {
	if username != "" {
		b.params.Username = username
	}
	return b
}

func (b *UserParamsBuilder) WithEmail(email model.Email) *UserParamsBuilder {
	if email != "" {
		b.params.Email = email
	}
	return b
}

func (b *UserParamsBuilder) WithOrderBy(orderBy string) *UserParamsBuilder {
	if orderBy != "" {
		b.params.OrderBy = orderBy
	}
	return b
}

func (b *UserParamsBuilder) Build() *UserParams {
	return b.params
}
