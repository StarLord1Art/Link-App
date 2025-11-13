package db

import (
	"LinkApp/internal/domain/entity"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

type LinkRepository struct {
	linksStorage map[string]entity.Link
}

func (lr *LinkRepository) generateShortToken(path string) string {
	salt := make([]byte, 16)
	_, err := rand.Read(salt)
	if err != nil {
		timestamp := time.Now().UnixNano()
		salt = []byte(fmt.Sprintf("%d", timestamp))
	}

	data := append([]byte(path), salt...)
	hash := sha256.Sum256(data)
	token := base64.URLEncoding.EncodeToString(hash[:])
	return strings.TrimRight(token, "=")[:8]
}

func (lr *LinkRepository) InitializeLinksStorage() {
	lr.linksStorage = make(map[string]entity.Link)
}

func (lr *LinkRepository) CreateShortLink(parsedLink *url.URL) (entity.Link, error) {
	for key, value := range lr.linksStorage {
		if value.OriginalLink == parsedLink.String() {
			return lr.linksStorage[key], nil
		}
	}

	token := lr.generateShortToken(parsedLink.Path)
	lr.linksStorage[token] = entity.Link{Token: token, OriginalLink: parsedLink.String()}

	return lr.linksStorage[token], nil
}

func (lr *LinkRepository) UseShortLink(token string) (entity.Link, error) {
	if _, ok := lr.linksStorage[token]; !ok {
		return entity.Link{}, errors.New("link not found")
	}

	return lr.linksStorage[token], nil
}
