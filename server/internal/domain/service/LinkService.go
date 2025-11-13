package service

import "LinkApp/internal/application/dto/response"

type LinkService interface {
	CreateShortLink(link string) (response.ShortLinkCreationResponseDto, error)
	UseShortLink(shortLink string) (string, error)
	InitializeLinksStorage()
}
