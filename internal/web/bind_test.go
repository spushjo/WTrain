package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/web/controller"
)

type sampleRequest struct {
	Name string `json:"name"`
	Reps int    `json:"reps"`
}

// TestRequestBodies drives a registry route with a Request type through the wiring New uses.
func TestRequestBodies(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	engine.POST("/sample", handlers(Route{Scope: ScopePublic, Request: sampleRequest{}, Handler: func(c *gin.Context) {
		c.String(http.StatusOK, controller.Body[sampleRequest](c).Name)
	}}, nil)...)

	for _, tc := range []struct {
		name, contentType, body string
		status                  int
		want                    string
	}{
		{
			"unknown_field_is_validation_failed", "application/json", `{"name":"squat","nmae":"x"}`,
			http.StatusBadRequest, `{"code":"validation_failed","fields":[{"field":"nmae","code":"unknown_field","params":{}}]}`,
		},
		{
			"wrong_type_is_validation_failed", "application/json", `{"reps":"eight"}`,
			http.StatusBadRequest, `{"code":"validation_failed","fields":[{"field":"reps","code":"invalid_format","params":{}}]}`,
		},
		{"malformed_json_is_bad_request", "application/json", `{"name":`, http.StatusBadRequest, `{"code":"bad_request","fields":[]}`},
		{"trailing_data_is_bad_request", "application/json", `{} {}`, http.StatusBadRequest, `{"code":"bad_request","fields":[]}`},
		{"form_content_type_is_bad_request", "application/x-www-form-urlencoded", `name=squat`, http.StatusBadRequest, `{"code":"bad_request","fields":[]}`},
		{"known_fields_reach_the_handler", "application/json; charset=utf-8", `{"name":"squat","reps":8}`, http.StatusOK, "squat"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/sample", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", tc.contentType)
			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, req)
			got := rec.Body.String()
			if tc.status != http.StatusOK {
				got = envelopeGist(t, rec.Body.Bytes())
			}
			if rec.Code != tc.status || got != tc.want {
				t.Errorf("body %s answered %d %s, want %d %s", tc.body, rec.Code, got, tc.status, tc.want)
			}
		})
	}
}

// envelopeGist keeps the envelope's code and fields, the parts a client acts on.
func envelopeGist(t *testing.T, body []byte) string {
	t.Helper()
	var env struct {
		Error struct {
			Code   string          `json:"code"`
			Fields json.RawMessage `json:"fields"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return "(not an error envelope: " + string(body) + ")"
	}
	out, _ := json.Marshal(env.Error)
	return string(out)
}
