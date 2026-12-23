package menu

import (
	udto "github.com/neosy/elengrab/internal/app/usecases/dto"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

type MenuActionOptions struct {
	ErrorText    string
	HasMetadata  bool
	HasShareLink bool
	Visibility   dtypes.MediaVisibility
}

type MenuActionOption func(*MenuActionOptions)

func applyMenuActionOptions(options *MenuActionOptions, opts ...MenuActionOption) {
	for _, opt := range opts {
		opt(options)
	}
}

func NewMenuActionOptions(opts ...MenuActionOption) MenuActionOptions {
	options := MenuActionOptions{}

	applyMenuActionOptions(&options, opts...)

	return options
}

func WithErrorText(text string) MenuActionOption {
	return func(m *MenuActionOptions) {
		m.ErrorText = text
	}
}

func WithShareLink(shareLink *udto.ShareLink) MenuActionOption {
	return func(m *MenuActionOptions) {
		m.HasShareLink = shareLink != nil
	}
}

func WithMetadata(metadataAvailable bool) MenuActionOption {
	return func(m *MenuActionOptions) {
		m.HasMetadata = metadataAvailable
	}
}

func WithVisibility(visibility dtypes.MediaVisibility) MenuActionOption {
	return func(m *MenuActionOptions) {
		m.Visibility = visibility
	}
}
