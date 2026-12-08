package closer

import "errors"

// Closer manages resource cleanup.
type Closer struct {
	callbacks []func() error
	closed    bool
}

// Add registers a cleanup callback.
func (c *Closer) Add(fn func() error) {
	if c.closed || fn == nil {
		return
	}

	c.callbacks = append(c.callbacks, fn)
}

// Close runs the registered cleanup callbacks.
func (c *Closer) Close() error {
	if c.closed {
		return nil
	}
	c.closed = true

	callbacks := c.callbacks
	c.callbacks = nil

	var errs []error
	for i := len(callbacks) - 1; i >= 0; i-- {
		if err := callbacks[i](); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

// NoError adapts a function without a return value to a cleanup callback.
func NoError(fn func()) func() error {
	return func() error {
		if fn != nil {
			fn()
		}
		return nil
	}
}
