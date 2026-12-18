package downloader

import (
	"context"
	"net/url"
	"strings"
	"uuid"

	apierrors "github.com/neosy/elengrab/internal/api/errors"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/policy"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/helper"
	qkeys "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/query_keys"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/types"
	httppaths "github.com/neosy/elengrab/internal/api/rest/server/internal/paths"
	dlink "github.com/neosy/elengrab/internal/domain/link"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	"github.com/neosy/elengrab/internal/pkg/errorx"
	"github.com/neosy/elengrab/internal/pkg/errorx/exceptionx"
	"github.com/neosy/elengrab/internal/pkg/idcodec"
	"github.com/valyala/fasthttp"
)

type shareLinkType uint8

const (
	shareLinkTypeNone shareLinkType = iota
	shareLinkTypeShare
	shareLinkTypeShort
)

type shareLink struct {
	shareType shareLinkType

	prefixPath string
	code       string

	shareLinkURLParts

	originalURL string
}

type shareLinkURLParts struct {
	linkURL    string
	pathSuffix string
}

func (h *DownloaderHandlers) redirectIfAuthRequired(ctx *fasthttp.RequestCtx) bool {
	if h.appMode == dtypes.AppModeAuthenticated {
		ctxUser := policy.ResolveUser(ctx)
		if ctxUser == nil || ctxUser.UserType() < dtypes.UserTypeUser {
			ctx.Redirect(httppaths.AuthLoginPath, fasthttp.StatusFound)
			return true
		}
	}
	return false
}

func (h *DownloaderHandlers) hasShareLink(ctx *fasthttp.RequestCtx, downloadID uuid.UUID) bool {
	count, _ := h.shareLink.CountByResource(ctx, dtypes.ShareResourceTypeMediaDownload, downloadID)
	return count != 0
}

func (h *DownloaderHandlers) buildChannelPageData(
	ctx context.Context,
	channelID uuid.UUID,
) pages.Channel {
	if channelID == uuid.Nil() {
		return pages.Channel{}
	}

	channel, _ := h.downloader.GetChannelByID(ctx, channelID)
	if channel == nil {
		return pages.Channel{}
	}

	encodeChannelID := idcodec.EncodeUUIDBase64URL(channelID)

	channelURL := httppaths.BuildChannelPath(channelID)

	return pages.Channel{
		EncodedChannelID: encodeChannelID,
		Title:            channel.Title,

		URL:      channelURL,
		ImageURL: httppaths.BuildChannelImagePath(channel.ExternalID, channel.Platform),

		Ext: pages.ChannelExt{
			ExtID:    channel.ExternalID,
			Platform: channel.Platform,
			URL:      channel.ChannelURL,
		},
	}
}

func (h *DownloaderHandlers) buildChannelHeaderPageData(ctx context.Context, channelID uuid.UUID) pages.ChannelHeader {
	if channelID == uuid.Nil() {
		return pages.ChannelHeader{}
	}

	channel, _ := h.downloader.GetChannelByID(ctx, channelID)
	if channel == nil {
		return pages.ChannelHeader{}
	}

	return pages.ChannelHeader{
		EncodedChannelID: idcodec.EncodeUUIDBase64URL(channelID),
		Title:            channel.Title,

		ImageURL: httppaths.BuildChannelImagePath(channel.ExternalID, channel.Platform),

		Ext: pages.ChannelExt{
			ExtID:    channel.ExternalID,
			Platform: channel.Platform,
			URL:      channel.ChannelURL,
			Username: channel.Username,
		},
		Show: true,
	}
}

func (h *DownloaderHandlers) resolveLink(
	ctx *fasthttp.RequestCtx,
	extractURL func(url string) shareLinkURLParts,
	codeKey qkeys.QueryKey,
	clickLink bool,
) (*shareLink, error) {
	code, ok := ctx.UserValue(codeKey.String()).(string)
	if !ok || code == "" {
		return nil, errorx.NewHTTPMessage("share code is required", fasthttp.StatusBadRequest)
	}

	url, ipAddress, userAgent, referrer := helper.ExtractRequestMeta(ctx)

	linkParts := extractURL(url)
	if linkParts.linkURL == "" {
		return nil, errorx.NewHTTPMessage("share link URL is invalid", fasthttp.StatusBadRequest)
	}

	var (
		link *dlink.Link
		err  error
	)

	if clickLink {
		link, err = h.shareLink.Click(ctx, linkParts.linkURL, ipAddress, userAgent, referrer)
	} else {
		link, err = h.shareLink.GetLastLinkByCode(ctx, code)
	}

	if err != nil {
		return nil, err
	}

	if link == nil {
		return nil, errorx.NewMessage("share link not found.", exceptionx.NOT_FOUND)
	}

	return &shareLink{
		code: code,

		shareLinkURLParts: linkParts,

		originalURL: link.OriginalURL,
	}, nil
}

func (h *DownloaderHandlers) resolveShortLink(ctx *fasthttp.RequestCtx, clickLink bool) (*shareLink, error) {
	shareLink, err := h.resolveLink(ctx, h.extractShortURL, qkeys.ShortCodeKey, clickLink)
	if err != nil {
		return nil, err
	}

	shareLink.shareType = shareLinkTypeShort
	shareLink.prefixPath = httppaths.ShareGroup

	return shareLink, err
}

func (h *DownloaderHandlers) resolveShareLink(ctx *fasthttp.RequestCtx, clickLink bool) (*shareLink, error) {
	shareLink, err := h.resolveLink(ctx, h.extractShareURL, qkeys.ShareCodeKey, clickLink)
	if err != nil {
		return nil, err
	}

	shareLink.shareType = shareLinkTypeShare
	shareLink.prefixPath = h.shortLinkPrefix

	return shareLink, err
}

func (h *DownloaderHandlers) resolveShortLinkToDownloadID(ctx *fasthttp.RequestCtx, clickLink bool) (*shareLink, uuid.UUID, error) {
	shortLink, err := h.resolveShortLink(ctx, clickLink)
	if err != nil {
		return nil, uuid.Nil(), err
	}

	downloadID, err := helper.ExtractUUIDFromURL(shortLink.originalURL)
	if err != nil {
		return nil, uuid.Nil(), errorx.Errorf(
			"failed to extract download ID from short link %v: %w", shortLink.linkURL, err,
		)
	}

	return shortLink, downloadID, nil
}

func (h *DownloaderHandlers) resolveShareLinkToDownloadID(ctx *fasthttp.RequestCtx, clickLink bool) (*shareLink, uuid.UUID, error) {
	shareLink, err := h.resolveShareLink(ctx, clickLink)
	if err != nil {
		return nil, uuid.Nil(), err
	}

	downloadID, err := helper.ExtractUUIDFromURL(shareLink.originalURL)
	if err != nil {
		return nil, uuid.Nil(), errorx.Errorf(
			"failed to extract download ID from share link %v: %w", shareLink.linkURL, err,
		)
	}

	return shareLink, downloadID, nil
}

func (h *DownloaderHandlers) prepareSearchQueryFilters(ctx context.Context, queryFilters *types.QueryFilters) (*types.QueryFilters, error) {
	if queryFilters == nil {
		return queryFilters, nil
	}

	searchQueryFilters := queryFilters.Clone()

	if filter, exists := searchQueryFilters.Find(qkeys.UserLoginKey); exists {
		searchQueryFilters.Delete(qkeys.UserLoginKey)

		user, err := h.authWeb.GetByLogin(ctx, filter.Value)
		if err != nil {
			return nil, apierrors.ErrUserNameIsIncorrect.Wrap(err)
		}

		searchQueryFilters.Add(qkeys.UserNameKey, user.Login)
	}

	if filter, exists := searchQueryFilters.Find(qkeys.UserIDKey); exists {
		userID, err := idcodec.DecodeUUIDBase64URL(filter.Value)
		if err != nil {
			return nil, apierrors.ErrUserNameIsIncorrect.Wrap(err)
		}

		searchQueryFilters.Delete(qkeys.UserIDKey)

		user, err := h.authWeb.GetByUserID(ctx, userID)
		if err != nil {
			return nil, apierrors.ErrUserNameIsIncorrect.Wrap(err)
		}

		searchQueryFilters.Add(qkeys.UserNameKey, user.Login)
	}

	return searchQueryFilters, nil
}

func (h *DownloaderHandlers) restoreSearchQueryFilters(ctx context.Context, searchQueryFilters *types.QueryFilters) (*types.QueryFilters, error) {
	if searchQueryFilters == nil {
		return searchQueryFilters, nil
	}

	queryFilters := searchQueryFilters.Clone()

	if filter, exists := queryFilters.Find(qkeys.UserNameKey); exists {
		queryFilters.Delete(filter.Key)

		user, err := h.authWeb.GetByLogin(ctx, filter.Value)
		if err != nil {
			return nil, apierrors.ErrUserNameIsIncorrect.Wrap(err)
		}

		queryFilters.Add(qkeys.UserIDKey, idcodec.EncodeUUIDBase64URL(user.UserID))
	}

	if filter, exists := queryFilters.Find(qkeys.UserLoginKey); exists {
		queryFilters.Delete(filter.Key)

		user, err := h.authWeb.GetByLogin(ctx, filter.Value)
		if err != nil {
			return nil, apierrors.ErrUserNameIsIncorrect.Wrap(err)
		}

		queryFilters.Add(qkeys.UserIDKey, idcodec.EncodeUUIDBase64URL(user.UserID))
	}

	return queryFilters, nil
}

func (h *DownloaderHandlers) extractShortURL(rawURL string) shareLinkURLParts {
	u, err := url.Parse(rawURL)
	if err != nil {
		return shareLinkURLParts{}
	}

	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 2 || "/"+parts[0] != h.shortLinkPrefix {
		return shareLinkURLParts{}
	}

	shortURL := u.Scheme + "://" + u.Host + "/" + strings.Join(parts[:2], "/")
	pathSuffix := strings.Join(parts[2:], "/")

	return shareLinkURLParts{
		linkURL:    shortURL,
		pathSuffix: pathSuffix,
	}
}

func (h *DownloaderHandlers) extractShareURL(rawURL string) shareLinkURLParts {
	u, err := url.Parse(rawURL)
	if err != nil {
		return shareLinkURLParts{}
	}

	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 2 || "/"+parts[0] != httppaths.ShareGroup {
		return shareLinkURLParts{}
	}

	shareURL := u.Scheme + "://" + u.Host + "/" + strings.Join(parts[:2], "/")
	pathSuffix := strings.Join(parts[2:], "/")

	return shareLinkURLParts{
		linkURL:    shareURL,
		pathSuffix: pathSuffix,
	}
}
