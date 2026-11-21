package collyx

import (
	"errors"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type extractState struct {
	err error
}

// Extractor is a sticky first-error DOM extractor.
// Children from Sub/Each/Parse share error state.
type Extractor struct {
	path  string
	root  *goquery.Selection
	state *extractState
}

func Extract(root *goquery.Selection, path string) *Extractor {
	x := &Extractor{path: path, root: root, state: &extractState{}}
	if root == nil || root.Length() == 0 {
		x.fail(path, errElementNotFound)
	}
	return x
}

func (x *Extractor) OK() bool {
	return x.state != nil && x.state.err == nil
}

func (x *Extractor) Err() error {
	if x.state == nil {
		return nil
	}
	return x.state.err
}

// Check fails with msg when ok is false.
func (x *Extractor) Check(ok bool, msg string) {
	if !x.OK() || ok {
		return
	}
	x.fail(x.path, errors.New(msg))
}

// Empty reports a missing/empty selection.
func (x *Extractor) Empty() bool {
	return x.root == nil || x.root.Length() == 0
}

// Sub scopes into a required node; missing fails.
func (x *Extractor) Sub(selector string) *Extractor {
	return x.sub(selector, true)
}

// OptSub scopes into an optional node.
func (x *Extractor) OptSub(selector string) *Extractor {
	return x.sub(selector, false)
}

func (x *Extractor) sub(selector string, required bool) *Extractor {
	return &Extractor{
		root:  x.node(selector, required),
		path:  x.childPath(selector),
		state: x.state,
	}
}

// Each iterates required matches; zero matches is an error.
// Returns visited count.
func (x *Extractor) Each(selector string, fn func(i int, item *Extractor)) int {
	return x.each(selector, fn, true)
}

// OptEach iterates matches. Returns visited count.
func (x *Extractor) OptEach(selector string, fn func(i int, item *Extractor)) int {
	return x.each(selector, fn, false)
}

func (x *Extractor) each(selector string, fn func(i int, item *Extractor), required bool) int {
	items := x.find(selector, required)
	if items == nil {
		return 0
	}

	visited := 0
	items.Each(func(i int, s *goquery.Selection) {
		if !x.OK() {
			return
		}

		fn(i, &Extractor{root: s, path: x.indexPath(selector, i), state: x.state})
		visited++
	})

	return visited
}

// Text returns normalized text; missing/empty fails.
func (x *Extractor) Text(selector string) string {
	return x.text(selector, true)
}

// OptText returns normalized text, or nil if missing/empty.
func (x *Extractor) OptText(selector string) *string {
	text := x.text(selector, false)
	if text == "" {
		return nil
	}
	return &text
}

func (x *Extractor) text(selector string, required bool) string {
	if sel := x.node(selector, required); sel != nil {
		text := strings.Join(strings.Fields(sel.Text()), " ")
		if required && text == "" {
			x.fail(x.childPath(selector), errEmptyValue)
		}
		return text
	}
	return ""
}

// Attr returns a required attribute; missing/empty fails.
func (x *Extractor) Attr(selector, attr string) string {
	return x.attr(selector, attr, true)
}

// OptAttr returns a trimmed attribute, or nil if missing/empty.
func (x *Extractor) OptAttr(selector, attr string) *string {
	value := x.attr(selector, attr, false)
	if value == "" {
		return nil
	}
	return &value
}

func (x *Extractor) attr(selector, attr string, required bool) string {
	if sel := x.node(selector, required); sel != nil {
		v, ok := sel.Attr(attr)
		v = strings.TrimSpace(v)
		if required {
			if !ok {
				x.fail(x.attrPath(selector, attr), errElementNotFound)
			} else if v == "" {
				x.fail(x.attrPath(selector, attr), errEmptyValue)
			}
		}
		return v
	}
	return ""
}

// Selection returns a required node; missing fails.
func (x *Extractor) Selection(selector string) *goquery.Selection {
	return x.selection(selector, true)
}

// OptSelection returns a node, or an empty selection if missing.
func (x *Extractor) OptSelection(selector string) *goquery.Selection {
	return x.selection(selector, false)
}

func (x *Extractor) selection(selector string, required bool) *goquery.Selection {
	if sel := x.node(selector, required); sel != nil {
		return sel
	}
	return new(goquery.Selection)
}

// Parse scopes into selector and runs parse.
func (x *Extractor) Parse[T any](selector string, parse func(*Extractor) (T, error)) T {
	value, _ := x.parse(selector, parse, true)
	return value
}

// OptParse returns nil for a missing node or a parse failure.
func (x *Extractor) OptParse[T any](selector string, parse func(*Extractor) (T, error)) *T {
	value, ok := x.parse(selector, parse, false)
	if !ok {
		return nil
	}
	return &value
}

func (x *Extractor) parse[T any](selector string, parse func(*Extractor) (T, error), required bool) (T, bool) {
	var zero T
	child := x.sub(selector, required)
	if !child.OK() || child.Empty() {
		return zero, false
	}

	v, err := parse(child)
	if err != nil {
		x.fail(x.childPath(selector), err)
		return zero, false
	}
	return v, child.OK()
}

func (x *Extractor) node(selector string, required bool) *goquery.Selection {
	if sel := x.find(selector, required); sel != nil {
		return sel.First()
	}
	return nil
}

func (x *Extractor) find(selector string, required bool) *goquery.Selection {
	if !x.OK() {
		return nil
	}

	var sel *goquery.Selection
	if selector == "" {
		sel = x.root
	} else {
		sel = x.root.Find(selector)
	}

	if sel.Length() == 0 && required {
		x.fail(x.childPath(selector), errElementNotFound)
	}
	return sel
}

func (x *Extractor) fail(path string, cause error) {
	if x == nil || x.state == nil || x.state.err != nil {
		return
	}
	x.state.err = &ExtractionError{Path: path, Cause: cause}
}

func (x *Extractor) childPath(selector string) string {
	if x == nil || x.path == "" {
		return selector
	}
	if selector == "" {
		return x.path
	}
	return x.path + " > " + selector
}

func (x *Extractor) attrPath(selector, attr string) string {
	return x.childPath(selector) + "@" + attr
}

func (x *Extractor) indexPath(selector string, index int) string {
	return x.childPath(selector) + "[" + strconv.Itoa(index) + "]"
}
