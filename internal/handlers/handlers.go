package handlers

import (
	"net/http"

	"kaspi-parser/internal/kaspi"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	kaspiClient *kaspi.Client
}

func NewHandler(client *kaspi.Client) *Handler {
	return &Handler{
		kaspiClient: client,
	}
}

type GetOffersRequest struct {
	URL       string `json:"url,omitempty"`
	ArticleID string `json:"articleId,omitempty"`
	AllPages  bool   `json:"allPages,omitempty"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func (h *Handler) GetOffers(c *gin.Context) {
	var req GetOffersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid JSON body: " + err.Error(),
		})
		return
	}

	var articleID string
	var err error

	if req.ArticleID != "" {
		articleID = req.ArticleID
	} else if req.URL != "" {
		articleID, err = kaspi.ExtractArticleID(req.URL)
		if err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "invalid_url",
				Message: err.Error(),
			})
			return
		}
	} else {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "missing_input",
			Message: "Either 'url' or 'articleId' must be provided",
		})
		return
	}

	var result *kaspi.ParseResult
	if req.AllPages {
		result, err = h.kaspiClient.GetOffers(articleID)
	} else {
		result, err = h.kaspiClient.GetOffersFirstPage(articleID)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "fetch_error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handler) GetOffersByID(c *gin.Context) {
	articleID := c.Param("id")
	if articleID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "missing_id",
			Message: "Article ID is required",
		})
		return
	}

	allPages := c.Query("all") == "true"

	var result *kaspi.ParseResult
	var err error

	if allPages {
		result, err = h.kaspiClient.GetOffers(articleID)
	} else {
		result, err = h.kaspiClient.GetOffersFirstPage(articleID)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "fetch_error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "kaspi-parser",
	})
}
