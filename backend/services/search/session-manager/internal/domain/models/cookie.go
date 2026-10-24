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

	// MaxAge is the time to live of the cookie in seconds.
	// If MaxAge is zero, the cookie will expire when the site session is closed.
	// If MaxAge is negative, the cookie has already expired.
	// Only for internal use.
	MaxAge int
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
	var maxAge int
	switch {
	case httpCookie.MaxAge > 0:
		maxAge = httpCookie.MaxAge
	case httpCookie.MaxAge == 0 && !httpCookie.Expires.IsZero():
		if until := time.Until(httpCookie.Expires); until > 0 {
			maxAge = int(until.Seconds())
		} else {
			maxAge = -1
		}
	case httpCookie.MaxAge == 0 && httpCookie.Expires.IsZero():
		maxAge = 0
	default:
		maxAge = -1
	}

	c.Name = httpCookie.Name
	c.Value = httpCookie.Value
	c.Path = httpCookie.Path
	c.Domain = httpCookie.Domain
	c.Secure = httpCookie.Secure
	c.MaxAge = maxAge
}

// Cookies is a versioned slice of cookies
type Cookies struct {
	Cookies    []*Cookie
	Generation Generation
}

func (cs Cookies) ToHTTP() []*http.Cookie {
	cookies := make([]*http.Cookie, len(cs.Cookies))
	for i, cookie := range cs.Cookies {
		cookies[i] = cookie.ToHTTP()
	}
	return cookies
}

func (cs *Cookies) FromHTTP(httpCookies []*http.Cookie) {
	cookies := make([]*Cookie, len(httpCookies))
	for i, c := range httpCookies {
		cookies[i] = &Cookie{}
		cookies[i].FromHTTP(c)
	}
	cs.Cookies = cookies
}

// Generation is a versioned cookie generation
type Generation struct{ v int64 }

func NewGeneration() Generation {
	return Generation{v: time.Now().UnixNano()}
}

func GenerationFromInt64(v int64) Generation { return Generation{v: v} }

func (g Generation) Int64() int64            { return g.v }
func (g Generation) After(o Generation) bool { return g.v > o.v }
func (g Generation) IsZero() bool            { return g.v == 0 }
func (g Generation) IsValid() bool           { return g.v >= 0 }
