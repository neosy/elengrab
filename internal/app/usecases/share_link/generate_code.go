package sharelink

func (u *shareLink) generateShortCode(url string) string {
	return u.link.GenerateLinkCode(url, "", u.options.ShortCodeLength, true)
}

func (u *shareLink) generateShareCode(url string, deterministic bool) string {
	return u.link.GenerateLinkCode(url, "", 0, deterministic)
}
