package configloader

import (
	"context"
	"fmt"
	"io"
	"os"

	envloader "github.com/sethvargo/go-envconfig"
	"gopkg.in/yaml.v3"
)

type option struct {
	fromFile bool
	filePath string

	fromReader bool
	reader     io.Reader

	fromEnv   bool
	envPrefix string

	validate bool
}

type Option func(*option)

func WithFile(filePath string) Option {
	return func(o *option) {
		o.fromFile = true
		o.filePath = filePath
	}
}

func WithReader(reader io.Reader) Option {
	return func(o *option) {
		o.fromReader = true
		o.reader = reader
	}
}

func WithEnv(envPrefix string) Option {
	return func(o *option) {
		o.fromEnv = true
		o.envPrefix = envPrefix
	}
}

func WithoutValidation() Option {
	return func(o *option) {
		o.validate = false
	}
}

func defaultOption() *option {
	return &option{
		validate: true,
	}
}

//nolint:gocyclo
func Load[C any](ctx context.Context, c *C, opts ...Option) error {
	o := defaultOption()
	for _, opt := range opts {
		opt(o)
	}

	if o.fromFile && o.filePath != "" {
		data, err := os.ReadFile(o.filePath)
		if err != nil {
			return fmt.Errorf("read file: %w", err)
		}

		if err := yaml.Unmarshal(data, c); err != nil {
			return fmt.Errorf("marshal yaml: %w", err)
		}
	}

	if o.fromReader {
		data, err := io.ReadAll(o.reader)
		if err != nil {
			return fmt.Errorf("read reader: %w", err)
		}

		if err := yaml.Unmarshal(data, c); err != nil {
			return fmt.Errorf("marshal yaml: %w", err)
		}
	}

	if o.fromEnv {
		lookuper := envloader.OsLookuper()
		if o.envPrefix != "" {
			lookuper = envloader.PrefixLookuper(o.envPrefix, lookuper)
		}
		err := envloader.ProcessWith(ctx, &envloader.Config{
			Target:   c,
			Lookuper: lookuper,
		})
		if err != nil {
			return fmt.Errorf("load from env: %w", err)
		}
	}

	// Validation if needed.
	if o.validate {
		var i any = c
		if v, ok := i.(interface{ Validate() error }); ok {
			if err := v.Validate(); err != nil {
				return fmt.Errorf("validate config: %w", err)
			}
		}
	}

	return nil
}
