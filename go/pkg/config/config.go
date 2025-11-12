package config

type (
	// Environment is the environment of the application.
	Environment string
)

const (
	// Test is a identifier for test environment.
	Test Environment = "test"
	// Local is a identifier for local environment.
	Local Environment = "local"
	// Development is a identifier for development environment.
	Development Environment = "development"
	// Production is a identifier for production environment.
	Production Environment = "production"
	// Load is a identifier for load environment.
	Load Environment = "load"
)

// String returns the string representation of the Environment.
func (e Environment) String() string {
	return string(e)
}
