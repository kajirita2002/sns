package pointer

// From returns a pointer to the passed value.
func From[T any](t T) *T {
	return &t
}
