package handler

import (
	"net/http"

	"git.in.zhihu.com/go/cafe/rest/defaults"
)

func NewEmpty() http.Handler {
	router := defaults.Router()

	router.Get("/", nil)
	return router
}
