package validator

type ErrorResource struct {
	Name string
	ID   *string
}

func NewErrorResource(name string, id *string) *ErrorResource {
	return &ErrorResource{
		Name: name,
		ID:   id,
	}
}
