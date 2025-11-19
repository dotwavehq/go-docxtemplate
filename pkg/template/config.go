package template

// Config holds the configuration for the template engine
type Config struct {
	StartDelim string
	EndDelim   string
}

// DefaultConfig returns the standard {{ }} delimiters
func DefaultConfig() Config {
	return Config{
		StartDelim: "{{",
		EndDelim:   "}}",
	}
}
