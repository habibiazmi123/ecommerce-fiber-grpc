package response

type ErrorMessage struct {
	StatusCode int         `json:"statusCode"`
	Message    string      `json:"message,omitempty"`
	Error      bool        `json:"error"`
	Messages   interface{} `json:"messages,omitempty"`
}
