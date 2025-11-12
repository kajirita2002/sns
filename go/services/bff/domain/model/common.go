package model

// PageInfo represents pagination information
type PageInfo struct {
	HasNextPage     bool    `json:"hasNextPage"`
	HasPreviousPage bool    `json:"hasPreviousPage"`
	StartCursor     *string `json:"startCursor"`
	EndCursor       *string `json:"endCursor"`
}

// FieldError represents a field-level error
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}
