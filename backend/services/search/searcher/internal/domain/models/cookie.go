package models

import "net/http"

type Cookie struct {
	Name   string
	Value  string
	Path   string
	Domain string
	Secure bool
}

func (c Cookie) ToHTTP() *http.Cookie {
	return &http.Cookie{
		Name:   c.Name,
		Value:  c.Value,
		Path:   c.Path,
		Domain: c.Domain,
		Secure: c.Secure,
	}
}

type Cookies []Cookie

func (c Cookies) ToHTTP() []*http.Cookie {
	result := make([]*http.Cookie, len(c))
	for i, cookie := range c {
		result[i] = cookie.ToHTTP()
	}
	return result
}
