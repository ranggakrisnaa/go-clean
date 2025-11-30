package model

// Swagger response wrappers for non-generic documentation

type UserResponseWrapper struct {
	Data   *UserResponse `json:"data"`
	Errors string        `json:"errors,omitempty"`
}

type BooleanResponseWrapper struct {
	Data   bool   `json:"data"`
	Errors string `json:"errors,omitempty"`
}

type ErrorResponseWrapper struct {
	Errors string `json:"errors"`
}
