package model

// Swagger response wrappers for non-generic documentation

type UserResponseWrapper struct {
	Data   *UserResponse `json:"data"`
	Errors string        `json:"errors,omitempty"`
}

type ContactResponseWrapper struct {
	Data   *ContactResponse `json:"data"`
	Errors string           `json:"errors,omitempty"`
}

type ContactListResponseWrapper struct {
	Data   []ContactResponse `json:"data"`
	Paging *PageMetadata     `json:"paging,omitempty"`
	Errors string            `json:"errors,omitempty"`
}

type AddressResponseWrapper struct {
	Data   *AddressResponse `json:"data"`
	Errors string           `json:"errors,omitempty"`
}

type AddressListResponseWrapper struct {
	Data   []AddressResponse `json:"data"`
	Paging *PageMetadata     `json:"paging,omitempty"`
	Errors string            `json:"errors,omitempty"`
}

type BooleanResponseWrapper struct {
	Data   bool   `json:"data"`
	Errors string `json:"errors,omitempty"`
}

type ErrorResponseWrapper struct {
	Errors string `json:"errors"`
}
