package api

import (
	"LinkApp/internal/application/dto/request"
	"LinkApp/internal/application/usecase"
	"encoding/json"
	"log"
	"net/http"
)

type LinkHandler struct {
	linkService usecase.LinkService
}

func (lh *LinkHandler) InitializeLinksStorage() {
	lh.linkService.InitializeLinksStorage()
}

func (lh *LinkHandler) CreateShortLink(w http.ResponseWriter, r *http.Request) {
	var body request.ShortLinkCreationRequestDto
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		log.Println(err)
		http.Error(w, "incorrect data format", http.StatusBadRequest)
		return
	}

	res, err := lh.linkService.CreateShortLink(body.Link)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(res)
	if err != nil {
		log.Println(err)
		return
	}
}

func (lh *LinkHandler) UseShortLink(w http.ResponseWriter, r *http.Request) {
	res, err := lh.linkService.UseShortLink(r.URL.String())
	if err != nil {
		log.Println(err)
		if err.Error() == "link not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusBadRequest)
		}
		return
	}

	http.Redirect(w, r, res, http.StatusFound)
}
