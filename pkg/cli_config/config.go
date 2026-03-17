package cli_config

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"github.com/urfave/cli/v3"
	"gopkg.in/yaml.v3"
)

var (
	cli_config *CLI[Config]
	// m                  = &map[any]any{}
	// configOnce sync.Once
	configErr error
)

func GetConfig[C Config]() (*CLI[C], error) {
	var zero *CLI[C]
	if val, ok := any(cli_config).(*CLI[C]); ok {
		return val, configErr
	}

	return zero, configErr
}

func NewCLIConfig[C Config](cfg C, opts ...Option[C]) (*CLI[C], error) {
	c := &CLI[C]{
		cfg:      cfg,
		debugger: NoOPDebugger{},
	}

	for _, opt := range opts {
		if err := opt.apply(c); err != nil {
			return nil, err
		}
	}

	return c, nil
}

type configContextKey struct{}

// SetUserID stores the user ID in the context.
func WithConfig[C Config](ctx context.Context, cli_config *CLI[C]) context.Context {
	return context.WithValue(ctx, configContextKey{}, cli_config)
}

var (
	ErrNotFound = errors.New("not found")
)

func GetConfigFromContext[C Config](ctx context.Context) (*CLI[C], error) {
	val := ctx.Value(configContextKey{})
	if config, ok := val.(*CLI[C]); ok {
		return config, nil
	}
	return nil, ErrNotFound
}

type Config interface {
	GetConfigSource() (string, error)
	SetConfigSource(string) error
}

// Config holds the server configuration
type CLI[C Config] struct {
	cfg      C
	debugger Debugger
}

func (c *CLI[C]) GetCfg() C {
	return c.cfg
}

// Before function that lets altsrc handle value resolution automatically
func (c *CLI[C]) Before(configsrc string) func(ctx context.Context, cli *cli.Command) (context.Context, error) {
	return func(ctx context.Context, cli *cli.Command) (context.Context, error) {
		// Set default config source if not already set
		src, err := c.cfg.GetConfigSource()
		if err != nil {
			return ctx, fmt.Errorf("get config src: %w", err)
		}
		c.debugger.Debug("src from default config", "src", src)
		if src == "" {
			c.debugger.Debug("src from default config was empty", "src", src, "configsrc", configsrc)
			c.cfg.SetConfigSource(configsrc)
		}

		src, err = c.cfg.GetConfigSource()
		if err != nil {
			return ctx, err
		}
		if err := c.Load(src); err != nil {
			return ctx, fmt.Errorf("load: %v", err)
		}

		// altsrc has already resolved values from config file, env vars, and command line
		// Now populate our config struct from the resolved flag values
		c, err = c.FromCommand(cli)
		if err != nil {
			return ctx, fmt.Errorf("populate config from resolved flags: %v", err)
		}

		return WithConfig(ctx, c), nil
	}
}

func (c *CLI[C]) Load(configSrc string) error {
	f, err := os.OpenFile(configSrc, os.O_CREATE, 0666)
	if err != nil {
		return err
	}
	buf, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	err = yaml.Unmarshal(buf, c.cfg)
	if err != nil {
		return err
	}

	return nil
}

// FromCommand populates the config from CLI command using reflection
func (c *CLI[C]) FromCommand(cli *cli.Command) (*CLI[C], error) {
	if c == nil || any(c.cfg) == nil {
		return nil, errors.New("empty cfg")
	}

	c.populateFromCommand(reflect.ValueOf(c.cfg).Elem(), cli, "")
	return c, nil
}

// populateFromCommand recursively populates config fields from CLI flags
func (c *CLI[C]) populateFromCommand(val reflect.Value, cli *cli.Command, prefix string) {
	typ := val.Type()

	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		fieldType := typ.Field(i)

		// Skip unexported fields
		if !field.CanSet() {
			continue
		}

		// Get flag name from yaml tag first, then json tag, then field name
		tag := fieldType.Tag.Get("yaml")
		if tag == "" {
			tag = fieldType.Tag.Get("json")
		}
		if tag == "" {
			tag = strings.ToLower(fieldType.Name)
		}

		// Parse tag to extract field name (remove options like omitempty)
		if commaIndex := strings.Index(tag, ","); commaIndex != -1 {
			tag = tag[:commaIndex]
		}

		// Build flag name with prefix
		flagName := tag
		if prefix != "" {
			flagName = prefix + "-" + tag
		}

		kind := field.Kind()

		// Handle nested structs
		if kind == reflect.Struct {
			c.populateFromCommand(field, cli, flagName)
			continue
		}

		// Handle primitive types
		switch kind {
		case reflect.String:
			value := cli.String(flagName)
			if value != "" {
				field.Set(reflect.ValueOf(value))
			}
			c.debugger.Debug("populate", "tag", tag, "value", value, "field", field.Interface())
		case reflect.Int:
			value := cli.Int(flagName)
			field.Set(reflect.ValueOf(value))
			c.debugger.Debug("populate", "tag", tag, "value", value, "field", field.Interface())

		case reflect.Bool:
			value := cli.Bool(flagName)
			field.Set(reflect.ValueOf(value))
			c.debugger.Debug("populate", "tag", tag, "value", value, "field", field.Interface())

		default:
			// Handle time.Duration specially
			if field.Type() == reflect.TypeOf(time.Duration(0)) {
				value := cli.Duration(flagName)
				field.Set(reflect.ValueOf(value))
			}
		}
	}
}

// LoadFromFile loads configuration from JSON or YAML file based on extension
func (c *CLI[C]) LoadFromFile(filename string) error {
	if filename == "" {
		return nil
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".json":
		return json.Unmarshal(data, c.cfg)
	case ".yaml", ".yml":
		return yaml.Unmarshal(data, c.cfg)
	default:
		// Try JSON first, then YAML
		if err := json.Unmarshal(data, c.cfg); err != nil {
			return yaml.Unmarshal(data, c.cfg)
		}
		return nil
	}
}
