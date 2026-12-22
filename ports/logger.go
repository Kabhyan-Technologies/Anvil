// Package ports defines Project Anvil's minimal, stable built-in port
// interfaces. Concrete adapters live under adapters/driven/.
package ports

// Logger is a structured logging port.
type Logger interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
	With(args ...any) Logger
}
