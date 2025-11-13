package usecase

import (
	"LinkApp/internal/application/dto/response"
	"LinkApp/internal/infrastructure/db"
	"errors"
	"log"
	"net/url"
	"strings"
)

type LinkService struct {
	linkRepository db.LinkRepository
}

func (ls *LinkService) InitializeLinksStorage() {
	ls.linkRepository.InitializeLinksStorage()
}

func (ls *LinkService) CreateShortLink(link string) (response.ShortLinkCreationResponseDto, error) {
	parsedLink, err := url.Parse(link)
	if err != nil {
		log.Println(err)
		return response.ShortLinkCreationResponseDto{}, errors.New("invalid link")
	} else if parsedLink.Scheme == "" || parsedLink.Host == "" {
		return response.ShortLinkCreationResponseDto{}, errors.New("invalid link")
	}

	res, err := ls.linkRepository.CreateShortLink(parsedLink)
	if err != nil {
		log.Println(err)
		return response.ShortLinkCreationResponseDto{}, err
	}
	shortLink := "http://localhost:8081/s/" + res.Token

	return response.ShortLinkCreationResponseDto{ShortLink: shortLink}, nil
}

func (ls *LinkService) UseShortLink(shortLink string) (string, error) {
	parsedShortLink, err := url.Parse(shortLink)
	if err != nil {
		log.Println(err)
		return "", errors.New("invalid short link")
	}

	res, err := ls.linkRepository.UseShortLink(strings.TrimPrefix(parsedShortLink.Path, "/s/"))
	if err != nil {
		log.Println(err)
		return "", err
	}

	return res.OriginalLink, nil
}
