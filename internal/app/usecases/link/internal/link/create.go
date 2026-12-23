package link

import (
	"context"

	"uuid"

	linkerr "github.com/neosy/elengrab/internal/app/usecases/link/errors"
	linkcode "github.com/neosy/elengrab/internal/app/usecases/link/internal/link_code"
	dlink "github.com/neosy/elengrab/internal/domain/link"
	"github.com/neosy/elengrab/internal/pkg/errorx"
	"github.com/neosy/elengrab/internal/pkg/errorx/exceptionx"
)

// maxGenLinkCodeAttempts defines the maximum number of attempts
const maxGenLinkCodeAttempts = 2

func (u *Link) Create(
	ctx context.Context,
	link *dlink.Link,
	linkCodeLength uint8,
	deterministic bool,
) (*dlink.Link, error) {
	if link == nil {
		u.logger.Warn("Nil pointer passed to function")
		return nil, linkerr.ErrFunctionNilParameter
	}

	// Generate a new UUID if not already set
	if link.LinkID == uuid.Nil() {
		link.LinkID = uuid.New()
	}

	var existsLinkCode bool

	if !deterministic {
		// Attempt to generate a unique link code (linkCode)
		// No more than maxGenLinkCodeAttempts times
		for range maxGenLinkCodeAttempts {
			// Generate the link code based on link ID and original URL
			link.ShortCode = linkcode.GenerateLinkCode(link.LinkID.String(), link.OriginalURL, linkCodeLength, deterministic)

			// Check if this link code already exists
			existsLinkCode, _ = u.linkRepo().ExistsActiveShortCode(ctx, link.ShortCode)
			if !existsLinkCode {
				break
			}
		}

		// If a unique linkCode could not be generated after all attempts
		if existsLinkCode {
			u.logger.Warn(
				"Failed to generate a unique linkCode",
				"originalURL", link.OriginalURL,
				"attempts", maxGenLinkCodeAttempts,
			)
		}
	} else {
		link.ShortCode = linkcode.GenerateLinkCode("", link.OriginalURL, linkCodeLength, deterministic)
	}

	link.Normalize()

	if err := link.Validate(); err != nil {
		return nil, err
	}

	// Insert the link into the repository
	err := u.linkRepo().Insert(ctx, link)
	if err != nil {
		u.logger.Warn(
			"Failed to insert record into repository",
			"error", err,
		)
		return nil, errorx.NewFromError(err, exceptionx.ERROR)
	}

	// Retrieve the link from the repository to return
	link, err = u.GetByLinkID(ctx, link.LinkID)
	if err != nil {
		u.logger.Warn(
			"Failed to get record from repository",
			"error", err,
		)
		return nil, err
	}

	return link, nil
}
