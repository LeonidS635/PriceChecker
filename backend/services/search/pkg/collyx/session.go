package collyx

import (
	"net/http"
	"net/http/cookiejar"
	"net/url"
)

// CollectorSession groups collectors that share one cookie jar.
// Use it for multi-step flows where cookies must persist across collectors.
type CollectorSession struct {
	opts []Option
	jar  *cookiejar.Jar
}

// NewCollectorSession creates a session with a shared cookie jar.
func NewCollectorSession(opts ...Option) *CollectorSession {
	jar, _ := cookiejar.New(nil)

	return &CollectorSession{
		opts: append([]Option(nil), opts...),
		jar:  jar,
	}
}

func (s *CollectorSession) NewCollector() *Collector {
	c := NewCollector(s.opts...)
	c.c.SetCookieJar(s.jar)

	return c
}

func (s *CollectorSession) Cookies(rawURL string) ([]*http.Cookie, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	return s.jar.Cookies(u), nil
}

func (s *CollectorSession) SetCookies(rawURL string, cookies []*http.Cookie) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return err
	}
	s.jar.SetCookies(u, cookies)

	return nil
}
