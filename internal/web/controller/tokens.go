package controller

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/service/tokensvc"
	"github.com/spushjo/wtrain/internal/web/apierr"
	"github.com/spushjo/wtrain/internal/web/apitypes"
	"github.com/spushjo/wtrain/internal/web/middleware"
)

// ListTokens answers GET /api/v1/tokens.
func ListTokens(tokens *tokensvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		list, err := tokens.List(c.Request.Context(), middleware.PrincipalOf(c).UserID)
		if err != nil {
			apierr.Write(c, err)
			return
		}
		items := make([]apitypes.ApiToken, 0, len(list))
		for _, t := range list {
			items = append(items, tokenBody(t))
		}
		c.JSON(http.StatusOK, apitypes.ApiTokenList{Items: items})
	}
}

// CreateToken answers POST /api/v1/tokens with the only copy of the token.
func CreateToken(tokens *tokensvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		body := Body[apitypes.CreateTokenRequest](c)
		input := tokensvc.Create{Name: body.Name, Scopes: body.Scopes}
		if body.ExpiresAt != nil {
			ms, _ := apitypes.ParseInstant(*body.ExpiresAt) // Validate accepted it
			input.ExpiresAtMs = &ms
		}
		created, token, err := tokens.Create(c.Request.Context(), middleware.PrincipalOf(c).UserID, input)
		if err != nil {
			apierr.Write(c, err)
			return
		}
		c.JSON(http.StatusCreated, apitypes.CreatedToken{ApiToken: tokenBody(created), Token: token})
	}
}

// RevokeToken answers DELETE /api/v1/tokens/{id}.
func RevokeToken(tokens *tokensvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := tokens.Revoke(c.Request.Context(), middleware.PrincipalOf(c).UserID, c.Param("id")); err != nil {
			apierr.Write(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func tokenBody(t tokensvc.Token) apitypes.ApiToken {
	return apitypes.ApiToken{
		ID: t.ID, Name: t.Name, TokenPrefix: t.TokenPrefix, Scopes: strings.Split(t.Scopes, ","),
		ExpiresAt: instantOrNull(t.ExpiresAtMs), LastUsedAt: instantOrNull(t.LastUsedAtMs),
		CreatedAt: apitypes.Instant(t.CreatedAtMs), RevokedAt: instantOrNull(t.RevokedAtMs),
	}
}

func instantOrNull(ms *int64) *string {
	if ms == nil {
		return nil
	}
	at := apitypes.Instant(*ms)
	return &at
}
