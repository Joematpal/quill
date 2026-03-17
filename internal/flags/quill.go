package flags

import (
	"path/filepath"
	"strings"

	altsrc "github.com/urfave/cli-altsrc/v3"
	cli "github.com/urfave/cli/v3"
)

type Flag = string

var (
	Flag_config = "config"
	Flag_target = "target"
	Flag_port   = "port"
	Flag_host   = "host"
)

func Quill(unmarshal func(b []byte, a any) error, configsrc string) []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{
			Name:        Flag_config,
			DefaultText: filepath.Join(filepath.Dir(configsrc), "config.yml"),
			Usage:       "Path to configuration file (JSON or YAML)",
			Aliases:     []string{"c"},
			Sources: cli.NewValueSourceChain(cli.EnvVar(ToEnv(Flag_config)), YAML(
				unmarshal,
				Flag_config,
				altsrc.StringSourcer(configsrc),
			)),
		},

		&cli.StringFlag{
			Name:  Flag_target,
			Usage: "Publish target: git, sftp, files",
			Sources: cli.NewValueSourceChain(cli.EnvVar(ToEnv(Flag_target)), YAML(
				unmarshal,
				Flag_target,
				altsrc.StringSourcer(configsrc),
			)),
		},

		&cli.StringFlag{
			Name:  Flag_port,
			Value: "3000",
			Usage: "Dev server port",
			Sources: cli.NewValueSourceChain(cli.EnvVar(ToEnv(Flag_port)), YAML(
				unmarshal,
				Flag_port,
				altsrc.StringSourcer(configsrc),
			)),
		},

		&cli.StringFlag{
			Name:  Flag_host,
			Value: "localhost",
			Usage: "Dev server hostname",
			Sources: cli.NewValueSourceChain(cli.EnvVar(ToEnv(Flag_host)), YAML(
				unmarshal,
				Flag_host,
				altsrc.StringSourcer(configsrc),
			)),
		},
	}
}

func YAML(unmarshal func(b []byte, a any) error, key string, source altsrc.Sourcer) *altsrc.ValueSource {
	return altsrc.NewValueSource(unmarshal, "yaml", key, source)
}

func ToEnv(in string) string {
	return "QUILL_" + strings.ReplaceAll(strings.ToUpper(in), "-", "_")
}
