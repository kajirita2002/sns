package log

// Encoder represents the encoding format of log messages.
type Encoder string

const (
	EncoderConsole Encoder = "console"
	EncoderJSON    Encoder = "json"
	EncoderGCP     Encoder = "gcp"
)

func (e Encoder) String() string {
	return string(e)
}

func isAcceptableEncoder(e Encoder) bool {
	return e == EncoderConsole || e == EncoderJSON || e == EncoderGCP
}
