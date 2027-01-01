package dto

type AskRequest struct {
	Prompt string `json:"prompt"`
	Reset  bool   `json:"reset"`
}

type AskResponse struct {
	Reply string `json:"reply,omitempty"`
	Role  string `json:"role"`
	Error string `json:"error,omitempty"`
}
