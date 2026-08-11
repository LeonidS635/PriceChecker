package models

import (
	"net/http"
	"time"
)

// Cookie is a lightweight representation of a http.Cookie
type Cookie struct {
	Name   string
	Value  string
	Path   string
	Domain string
	Secure bool

	// ExpiresAt is the time when the cookie expires.
	// If ExpiresAt is zero, the cookie will expire when the site session is closed.
	// Only for internal use.
	ExpiresAt time.Time
}

func (c *Cookie) ToHTTP() *http.Cookie {
	return &http.Cookie{
		Name:   c.Name,
		Value:  c.Value,
		Path:   c.Path,
		Domain: c.Domain,
		Secure: c.Secure,
	}
}

func (c *Cookie) FromHTTP(httpCookie *http.Cookie) {
	var expiresAt time.Time
	switch {
	case httpCookie.MaxAge < 0:
		expiresAt = time.Now()
	case httpCookie.MaxAge > 0:
		expiresAt = time.Now().Add(time.Duration(httpCookie.MaxAge) * time.Second)
	default:
		expiresAt = httpCookie.Expires
	}

	c.Name = httpCookie.Name
	c.Value = httpCookie.Value
	c.Path = httpCookie.Path
	c.Domain = httpCookie.Domain
	c.Secure = httpCookie.Secure
	c.ExpiresAt = expiresAt
}

// Cookies is a slice of cookies
type Cookies []*Cookie

func (cs Cookies) ToHTTP() []*http.Cookie {
	cookies := make([]*http.Cookie, len(cs))
	for i, cookie := range cs {
		cookies[i] = cookie.ToHTTP()
	}
	return cookies
}

func (cs *Cookies) FromHTTP(httpCookies []*http.Cookie) {
	cookies := make(Cookies, len(httpCookies))
	for i, c := range httpCookies {
		cookies[i] = &Cookie{}
		cookies[i].FromHTTP(c)
	}
	*cs = cookies
}
