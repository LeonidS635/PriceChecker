package storage

import (
	"encoding/json"

	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/domain/models"
)

type cookieDTO struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Path   string `json:"path"`
	Domain string `json:"domain"`
	Secure bool   `json:"secure"`
}

func (c *cookieDTO) toBytes() ([]byte, error) {
	return json.Marshal(c)
}

func (c *cookieDTO) fromBytes(bytes []byte) error {
	return json.Unmarshal(bytes, c)
}

func (c *cookieDTO) toModel() *models.Cookie {
	return &models.Cookie{
		Name:   c.Name,
		Value:  c.Value,
		Path:   c.Path,
		Domain: c.Domain,
		Secure: c.Secure,
	}
}

func (c *cookieDTO) fromModel(model *models.Cookie) {
	c.Name = model.Name
	c.Value = model.Value
	c.Path = model.Path
	c.Domain = model.Domain
	c.Secure = model.Secure
}

// Cookies is a slice of cookies
type cookiesDTO []*cookieDTO

func (cs cookiesDTO) toBytes() ([]byte, error) {
	return json.Marshal(cs)
}

func (cs *cookiesDTO) fromBytes(bytes []byte) error {
	return json.Unmarshal(bytes, cs)
}

func (cs cookiesDTO) toModel() models.Cookies {
	cookies := make(models.Cookies, len(cs))
	for i, cookie := range cs {
		cookies[i] = cookie.toModel()
	}
	return cookies
}

func (cs *cookiesDTO) fromModel(model models.Cookies) {
	cookies := make(cookiesDTO, len(model))
	for i, cookie := range model {
		cookies[i] = &cookieDTO{}
		cookies[i].fromModel(cookie)
	}
	*cs = cookies
}
