package controller

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/web/apierr"
	"github.com/spushjo/wtrain/internal/web/apitypes"
)

const bodyKey = "wtrain.body"

// BindJSON decodes the request body into a new value of proto's type for Body, rejecting unknown fields
// (04-api.md, "Conventions"), then applies the type's Validate method when it has one (04, "Shapes").
func BindJSON(proto any) gin.HandlerFunc {
	t := reflect.TypeOf(proto)
	return func(c *gin.Context) {
		if c.ContentType() != "application/json" {
			apierr.Write(c, apierr.BadRequest("The request body must be application/json."))
			return
		}
		v := reflect.New(t).Interface()
		dec := json.NewDecoder(c.Request.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(v); err != nil {
			apierr.Write(c, decodeError(err))
			return
		}
		if _, err := dec.Token(); !errors.Is(err, io.EOF) {
			if tooLarge(err) {
				apierr.Write(c, apierr.PayloadTooLarge)
			} else {
				apierr.Write(c, apierr.BadRequest("The request body holds more than one JSON value."))
			}
			return
		}
		if v, ok := v.(interface{ Validate() []apitypes.FieldError }); ok {
			if fields := v.Validate(); len(fields) > 0 {
				apierr.Write(c, apierr.Validation(fields...))
				return
			}
		}
		c.Set(bodyKey, v)
	}
}

// Body is the request body BindJSON decoded.
func Body[T any](c *gin.Context) *T {
	return c.MustGet(bodyKey).(*T)
}

func decodeError(err error) *apierr.Error {
	if tooLarge(err) {
		return apierr.PayloadTooLarge
	}
	// encoding/json reports an unknown field only in its message.
	if name, ok := strings.CutPrefix(err.Error(), `json: unknown field "`); ok {
		return apierr.Validation(apitypes.FieldError{Field: strings.TrimSuffix(name, `"`), Code: "unknown_field", Params: map[string]string{}})
	}
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		return apierr.Validation(apitypes.FieldError{Field: typeErr.Field, Code: "invalid_format", Params: map[string]string{}})
	}
	return apierr.BadRequest("The request body is not valid JSON.")
}

// tooLarge is middleware.BodyLimit stopping the read at its limit.
func tooLarge(err error) bool {
	_, ok := errors.AsType[*http.MaxBytesError](err)
	return ok
}
