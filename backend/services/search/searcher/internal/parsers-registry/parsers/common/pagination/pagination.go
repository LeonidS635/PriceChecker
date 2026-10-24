package pagination

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

var (
	ErrLoop          = errors.New("pagination loop")
	ErrLimit         = errors.New("pagination limit exceeded")
	ErrNoCurrentPage = errors.New("no current page")
)

type Visitor interface {
	Visit(url string, hdr http.Header) error
}

// Pager follows a chain of page URLs set via SetNext.
type Pager struct {
	current string
	next    string
	limit   int
}

type Option func(*Pager)

// WithLimit sets a max page count; 0 means no limit.
func WithLimit(n int) Option {
	return func(p *Pager) {
		p.limit = n
	}
}

func New(start string, opts ...Option) *Pager {
	p := &Pager{current: start}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// SetNext sets the next URL, resolved against the current page.
func (p *Pager) SetNext(raw string) error {
	if p.current == "" {
		return ErrNoCurrentPage
	}

	base, err := url.Parse(p.current)
	if err != nil {
		return err
	}
	ref, err := url.Parse(raw)
	if err != nil {
		return err
	}

	p.next = base.ResolveReference(ref).String()
	return nil
}

// Follow visits pages until there is no next page or the limit is reached.
func (p *Pager) Follow(v Visitor) error {
	seen := make(map[string]struct{})
	for pages := 0; p.current != ""; pages++ {
		if _, ok := seen[p.current]; ok {
			return fmt.Errorf("%w at %s", ErrLoop, p.current)
		}
		seen[p.current] = struct{}{}

		if p.limit > 0 && pages >= p.limit {
			return fmt.Errorf("%w: %d", ErrLimit, p.limit)
		}

		p.next = ""

		if err := v.Visit(p.current, nil); err != nil {
			return err
		}

		p.current = p.next
	}

	return nil
}
