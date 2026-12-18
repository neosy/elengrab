package link

import (
	"context"
	"fmt"

	"github.com/neosy/elengrab/internal/app/usecases/dto"
	linkerr "github.com/neosy/elengrab/internal/app/usecases/link/errors"
	dlink "github.com/neosy/elengrab/internal/domain/link"
	"github.com/neosy/elengrab/internal/pkg/errorx"
	"github.com/neosy/elengrab/internal/pkg/errorx/exceptionx"
)

func (u *link) Create(ctx context.Context, req *dto.CreateLinkRequest) (*dlink.Link, error) {
	if req == nil {
		return nil, linkerr.ErrFunctionNilParameter
	}

	// Checking fields from the request
	err := u.validateCreateRequestFields(req)
	if err != nil {
		u.logger.Error(
			"Ошибка при проверке полей из запроса",
			"error", err,
		)

		return nil, fmt.Errorf("error validating fields: %v", err)
	}

	// Transform the incoming request into a domain model
	link := u.mappers.MapCreateLinkRequestDtoToDomain(req)

	// Set the default link code length from the configuration
	linkCodeLength := u.options.LinkCodeLength
	// If the request specifies the short_code length and it is greater than zero, we use it
	if req.LinkCodeLength != nil && *req.LinkCodeLength > 0 {
		linkCodeLength = *req.LinkCodeLength
	}

	deterministic := u.options.Deterministic
	if req.Deterministic != nil {
		deterministic = *req.Deterministic
	}

	// Create a record
	link, err = u.link.Create(ctx, link, linkCodeLength, deterministic)
	if err != nil {
		return nil, err
	}

	return link, err
}

func (u *link) validateCreateRequestFields(req *dto.CreateLinkRequest) error {
	if req.OriginalURL == "" {
		u.logger.Error(
			"The originalURL field is empty.",
		)

		return errorx.New("originalURL is empty", exceptionx.VALIDATE)
	}

	return nil
}
