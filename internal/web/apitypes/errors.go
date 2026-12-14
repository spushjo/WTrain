package apitypes

// ErrorEnvelope is the body of every 4xx and 5xx response (04-api.md, "Error envelope").
type ErrorEnvelope struct {
	Error ErrorBody `json:"error"`
}

// ErrorBody says what went wrong, for people (message) and for the frontend (message_key, fields).
type ErrorBody struct {
	Code       string       `json:"code" example:"validation_failed"`
	Message    string       `json:"message" example:"Some request fields are invalid."`
	MessageKey string       `json:"message_key" example:"api.error.validation_failed"`
	Fields     []FieldError `json:"fields"`
	RequestID  string       `json:"request_id" example:"019a1b2c-3d4e-7f50-8a6b-7c8d9e0f1a2b"`
}

// FieldError is one entry of the error envelope's fields; params fill the api.field.<code> copy.
type FieldError struct {
	Field  string            `json:"field" example:"reps"`
	Code   string            `json:"code" example:"out_of_range"`
	Params map[string]string `json:"params"`
}
