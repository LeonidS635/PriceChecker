package models

type Cookie struct {
	Name   string
	Value  string
	Path   string
	Domain string
	Secure bool
}

type Cookies []Cookie
