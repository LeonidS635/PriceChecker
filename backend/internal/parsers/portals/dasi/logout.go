package dasi

import "context"

func (d Dasi) Logout(ctx context.Context) error {
	if err := d.logoutC.Visit(logoutURL); err != nil {
		return err
	}

	*d.csrfToken = ""

	return nil
}
