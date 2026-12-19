package dasi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"

	"github.com/gocolly/colly/v2"
)

var csrfTokenPattern = regexp.MustCompile(`"csrfToken"\s*:\s*("(?:[^"\\]|\\.)+")`)

type loginParams struct {
	Username string `json:"username"`
	Password string `json:"password"`
	StartURL string `json:"startUrl"`
}

func (d Dasi) configureLogin() {
	d.sessionC.OnResponse(func(r *colly.Response) {
		var resp struct {
			SessionURL string `json:"returnValue"`
		}
		if err := json.Unmarshal(r.Body, &resp); err != nil {
			d.loginState.err = fmt.Errorf("decode DASI login response: %w", err)
			return
		}

		d.loginState.sessionURL = resp.SessionURL
	})

	d.csrfC.OnResponse(func(r *colly.Response) {
		match := csrfTokenPattern.FindSubmatch(r.Body)
		if match == nil {
			d.loginState.err = errors.New("DASI CSRF token not found in /myprofile")
			return
		}

		// The profile embeds the token as a JSON string with escaped characters.
		if err := json.Unmarshal(match[1], d.csrfToken); err != nil {
			d.loginState.err = fmt.Errorf("decode DASI CSRF token: %w", err)
		}
	})
}

func (d Dasi) Login(ctx context.Context, username string, password string) error {
	*d.loginState = loginSharedState{}

	req := apexRequest[loginParams]{
		Namespace: "applauncher",
		Classname: "LoginFormController",
		Method:    "loginGetPageRefUrl",
		Params: loginParams{
			Username: username,
			Password: password,
			StartURL: profilePath,
		},
	}

	body, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("encode DASI login request: %w", err)
	}

	headers := http.Header{}
	headers.Set("Content-Type", "application/json")

	if err := d.sessionC.Request(http.MethodPost, executeURL, bytes.NewReader(body), nil, headers); err != nil {
		return err
	}
	if d.loginState.err != nil {
		return d.loginState.err
	}

	if d.loginState.sessionURL == "" {
		return errors.New("DASI session URL not found")
	}

	if err := d.loginC.Visit(d.loginState.sessionURL); err != nil {
		return err
	}

	if err := d.csrfC.Visit(profileURL); err != nil {
		return err
	}
	if d.loginState.err != nil {
		return d.loginState.err
	}

	if *d.csrfToken == "" {
		return errors.New("empty DASI CSRF token")
	}

	return nil
}
