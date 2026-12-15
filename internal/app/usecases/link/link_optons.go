package link

const defaultShortCodeLength = 8

type LinkOption func(*LinkOptions)

type LinkOptions struct {
	// Base URL for links
	BaseURL string

	// Length of the generated link code
	LinkCodeLength uint8

	// Determines whether the link code generation is deterministic or not
	Deterministic bool
}

func DefaultLinkOptions() LinkOptions {
	return LinkOptions{
		LinkCodeLength: defaultShortCodeLength,
		Deterministic:  false,
	}
}

func newLinkOptions(opts ...LinkOption) LinkOptions {
	options := LinkOptions{}

	for _, opt := range opts {
		opt(&options)
	}

	return options
}

func WithBaseURL(url string) LinkOption {
	return func(o *LinkOptions) {
		o.BaseURL = url
	}
}

func WithLinkCodeLength(length uint8) LinkOption {
	return func(o *LinkOptions) {
		o.LinkCodeLength = length
	}
}

func WithDeterministic(deterministic bool) LinkOption {
	return func(o *LinkOptions) {
		o.Deterministic = deterministic
	}
}
