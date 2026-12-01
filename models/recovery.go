package models

// Recovery contains only static operator guidance, safe to share over MCP.
type Recovery struct {
	Code string `json:"code"`
	Zh   string `json:"zh"`
	En   string `json:"en"`
}
