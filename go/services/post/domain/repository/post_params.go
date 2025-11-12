package repository

type PostParams struct {
	PageSize  int
	PageToken string
	Filter    *PostFilter
	OrderBy   []string
}

type PostFilter struct {
	Title string
	Body string
}

type PostParamsBuilder struct {
	params *PostParams
}

func NewPostParamsBuilder() *PostParamsBuilder {
	return &PostParamsBuilder{
		params: &PostParams{
			PageSize:  10,
			PageToken: "",
			Filter:    &PostFilter{},
			OrderBy:   []string{"created_at DESC"},
		},
	}
}

func (b *PostParamsBuilder) WithPageSize(pageSize int) *PostParamsBuilder {
	if pageSize > 0 {
		b.params.PageSize = pageSize
	}
	return b
}

func (b *PostParamsBuilder) WithPageToken(pageToken string) *PostParamsBuilder {
	if pageToken != "" {
		b.params.PageToken = pageToken
	}
	return b
}

func (b *PostParamsBuilder) WithFilter(filter *PostFilter) *PostParamsBuilder {
	if filter != nil {
		b.params.Filter = &PostFilter{
			Title: filter.Title,
			Body: filter.Body,
		}
	}
	return b
}

func (b *PostParamsBuilder) WithOrderBy(orderBy ...string) *PostParamsBuilder {
	if len(orderBy) > 0 {
		b.params.OrderBy = orderBy
	}
	return b
}

func (b *PostParamsBuilder) Build() *PostParams {
	return b.params
}
