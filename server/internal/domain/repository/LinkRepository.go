package repository

import (
	"LinkApp/internal/domain/entity"
	"net/url"
)

type LinkRepository interface {
	CreateShortLink(parsedLink *url.URL) (entity.Link, error)
	UseShortLink(token string) (entity.Link, error)
	InitializeLinksStorage()
}
