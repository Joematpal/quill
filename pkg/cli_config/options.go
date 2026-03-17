package cli_config

type Option[C Config] interface {
	apply(*CLI[C]) error
}

type applyOptionFunc[C Config] func(*CLI[C]) error

func (f applyOptionFunc[C]) apply(cli *CLI[C]) error {
	return f(cli)
}

type Debugger interface {
	Debug(msg string, args ...any)
}

type NoOPDebugger struct{}

func (d NoOPDebugger) Debug(msg string, args ...any) {}

func WithDebugger[C Config](debugger Debugger) Option[C] {
	return applyOptionFunc[C](func(c *CLI[C]) error {
		c.debugger = debugger
		return nil
	})
}
