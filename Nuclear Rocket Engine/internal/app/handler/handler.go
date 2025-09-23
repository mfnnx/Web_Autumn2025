package handler

import (
	"net/http"
	"strconv"
	"strings"

	"Nuclear_Rocket_Engine/internal/app/repository"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	Repo *repository.Repository
}

func New(repo *repository.Repository) *Handler {
	return &Handler{Repo: repo}
}

func (h *Handler) Index(c *gin.Context) {
	search := strings.TrimSpace(c.Query("search_gas"))

	gases := h.Repo.ListGases()
	if search != "" {
		qLower := strings.ToLower(search)
		filtered := make([]repository.Gas, 0, len(gases))
		for _, g := range gases {
			if strings.Contains(strings.ToLower(g.Title), qLower) ||
				strings.Contains(strings.ToLower(g.Description), qLower) {
				filtered = append(filtered, g)
			}
		}
		gases = filtered
	}

	c.HTML(http.StatusOK, "index.html", gin.H{
		"cards":          gases,
		"count":          h.Repo.CartCount(),
		"search_service": search,
	})
}

// Страница описания газа
func (h *Handler) Service(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.String(http.StatusBadRequest, "invalid id")
		return
	}

	g, ok := h.Repo.GetGasByID(id)
	if !ok {
		c.String(http.StatusNotFound, "not found")
		return
	}

	c.HTML(http.StatusOK, "detail.html", gin.H{
		"title": g.Title,
		"desc":  g.Description,
		"img":   g.ImageURL,
		"count": h.Repo.CartCount(),
	})
}

// Страница заявки
func (h *Handler) Cart(c *gin.Context) {
	gases := h.Repo.ListCartGases()

	c.HTML(http.StatusOK, "request.html", gin.H{
		"services": gases,
		"count":    h.Repo.CartCount(),
	})
}
