package apierr_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/web/apierr"
)

func write(err error) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	apierr.Write(c, err)
	return rec
}

func TestWrite(t *testing.T) {
	t.Run("an_api_error_keeps_its_code_when_wrapped", func(t *testing.T) {
		rec := write(fmt.Errorf("login: %w", apierr.InvalidCredentials))
		if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), `"code":"invalid_credentials"`) {
			t.Errorf("a wrapped invalid_credentials answered %d %s, want 401 invalid_credentials", rec.Code, rec.Body)
		}
	})

	t.Run("an_unexpected_error_is_500_internal_without_its_details", func(t *testing.T) {
		rec := write(errors.New("database is locked: /var/lib/wtrain/wtrain.db"))
		if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), `"code":"internal"`) ||
			strings.Contains(rec.Body.String(), "wtrain.db") {
			t.Errorf("an unexpected error answered %d %s, want 500 internal with the details only in the log", rec.Code, rec.Body)
		}
	})
}
