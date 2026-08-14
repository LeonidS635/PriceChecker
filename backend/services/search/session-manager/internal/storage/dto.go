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
type cookiesDTO struct {
	Cookies    []*cookieDTO `json:"cookies"`
	Generation int64        `json:"generation"`
}

func (cs cookiesDTO) toBytes() ([]byte, error) {
	return json.Marshal(cs)
}

func (cs *cookiesDTO) fromBytes(bytes []byte) error {
	return json.Unmarshal(bytes, cs)
}

func (cs cookiesDTO) toModel() models.Cookies {
	cookies := make([]*models.Cookie, len(cs.Cookies))
	for i, cookie := range cs.Cookies {
		cookies[i] = cookie.toModel()
	}
	return models.Cookies{
		Cookies:    cookies,
		Generation: models.GenerationFromInt64(cs.Generation),
	}
}

func (cs *cookiesDTO) fromModel(model models.Cookies) {
	cookies := make([]*cookieDTO, len(model.Cookies))
	for i, cookie := range model.Cookies {
		cookies[i] = &cookieDTO{}
		cookies[i].fromModel(cookie)
	}
	*cs = cookiesDTO{
		Cookies:    cookies,
		Generation: model.Generation.Int64(),
	}
}
