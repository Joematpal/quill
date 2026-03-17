package quill

import "github.com/joematpal/quill/pkg/cli_config"

type Site struct {
	Title   string `yaml:"title" json:"title"`
	BaseURL string `yaml:"base_url" json:"base_url"`
}

type Build struct {
	Content   string `yaml:"content" json:"content"`
	Output    string `yaml:"output" json:"output"`
	Static    string `yaml:"static" json:"static"`
	Templates string `yaml:"templates" json:"templates"`
}

type Git struct {
	Branch string `yaml:"branch" json:"branch"`
	Remote string `yaml:"remote" json:"remote"`
}

type SFTP struct {
	Host string `yaml:"host" json:"host"`
	User string `yaml:"user" json:"user"`
	Path string `yaml:"path" json:"path"`
	Key  string `yaml:"key" json:"key"`
}

type Files struct {
	Path string `yaml:"path" json:"path"`
}

type Publish struct {
	Git   Git   `yaml:"git" json:"git"`
	SFTP  SFTP  `yaml:"sftp" json:"sftp"`
	Files Files `yaml:"files" json:"files"`
}

type ServerConfig struct {
	Host string `yaml:"host" json:"host"`
	Port string `yaml:"port" json:"port"`
}

// ContentType represents a content type configuration
type ContentType struct {
	Directory       string                 `yaml:"directory" json:"directory"`
	Template        string                 `yaml:"template" json:"template"`
	URLPattern      string                 `yaml:"url_pattern" json:"url_pattern"`
	FilenamePattern string                 `yaml:"filename_pattern" json:"filename_pattern"`
	Metadata        map[string]interface{} `yaml:"metadata" json:"default_metadata"`
}

type Config struct {
	// yaml config file location.
	Config   string `yaml:"config" json:"config"`
	LogDest  string `yaml:"log-dest"`
	LogLevel string `yaml:"log-level"`

	// Static site generator configuration
	Site         Site                    `yaml:"site" json:"site"`
	Build        Build                   `yaml:"build" json:"build"`
	Publish      Publish                 `yaml:"publish" json:"publish"`
	Server       ServerConfig            `yaml:"server" json:"server"`
	ContentTypes map[string]*ContentType `yaml:"content_types" json:"content_types"`
}

var _ cli_config.Config = (*Config)(nil)

func (c *Config) GetConfigSource() (string, error) {
	return c.Config, nil
}

func (c *Config) SetConfigSource(src string) error {
	c.Config = src
	return nil
}
