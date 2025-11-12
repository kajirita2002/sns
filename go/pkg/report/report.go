package report

const (
	// Info severity.
	Info Severity = iota
	// Warn severity.
	Warn
	// Error severity.
	Error
)

// Severity is sets the severity of the error on exception monitoring service.
type Severity int
