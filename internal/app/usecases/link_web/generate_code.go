package linkweb

func (u *linkWeb) generateShortCode(url string) string {
	return u.link.GenerateLinkCode(url, "", u.options.ShortCodeLength, true)
}

func (u *linkWeb) generateShareCode(url string, deterministic bool) string {
	return u.link.GenerateLinkCode(url, "", 0, deterministic)
}
