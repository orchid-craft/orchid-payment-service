package v1

// HTTP request limits.
const (
	maxRequestBodyBytes int64 = 1 << 20
)

// HTTP headers and content types.
const (
	headerContentType = "Content-Type"
	contentTypeJSON   = "application/json"
)

// HTTP error response fields.
const (
	errorResponseField = "error"
)
