package env

type Environment string

const (
	EnvironmentDev   Environment = "development"
	EnvironmentPrd   Environment = "production"
	EnvironmentLocal Environment = "local"
	EnvironmentLoad  Environment = "load"
	EnvironmentTest  Environment = "test"
)

func FromName(s string) Environment {
	return Environment(s)
}

func FromShortName(s string) Environment {
	switch s {
	case "dev":
		return EnvironmentDev
	case "prd":
		return EnvironmentPrd
	case "local":
		return EnvironmentLocal
	case "load":
		return EnvironmentLoad
	case "test":
		return EnvironmentTest
	}
	return Environment(s)
}

func (e Environment) String() string {
	return string(e)
}

func (e Environment) ShortName() string {
	switch e {
	case EnvironmentDev:
		return "dev"
	case EnvironmentPrd:
		return "prd"
	case EnvironmentLocal:
		return "local"
	case EnvironmentLoad:
		return "load"
	case EnvironmentTest:
		return "test"
	default:
		return string(e)
	}
}

func (e Environment) IsDev() bool {
	return e == EnvironmentDev
}

func (e Environment) IsPrd() bool {
	return e == EnvironmentPrd
}

func (e Environment) IsLocal() bool {
	return e == EnvironmentLocal
}

func (e Environment) IsLoad() bool {
	return e == EnvironmentLoad
}

func (e Environment) IsTest() bool {
	return e == EnvironmentTest
}

// IsTemporary returns true when app is running on temporary environment like local or CI.
func (e Environment) IsTemporary() bool {
	return e != EnvironmentDev && e != EnvironmentPrd && e != EnvironmentLoad
}
