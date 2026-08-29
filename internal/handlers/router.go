package handlers

import (
	"encoding/json"
	"personal-command-center-api/internal/config"
	"personal-command-center-api/internal/responses"
)

type RequestPayload struct {
	Action  string          `json:"action"`
	Payload json.RawMessage `json:"payload"`
}

type Router struct {
	Config *config.Config
}

func NewRouter(cfg *config.Config) *Router {
	return &Router{
		Config: cfg,
	}
}

func (r *Router) Handle(reqBody string) responses.APIResponse {
	var req RequestPayload
	if err := json.Unmarshal([]byte(reqBody), &req); err != nil {
		return responses.Error("INVALID_REQUEST", "Failed to parse request JSON")
	}

	if req.Action == "" {
		return responses.Error("VALIDATION_ERROR", "Action is required")
	}

	switch req.Action {
	case "ping":
		return responses.Success("pong")
	// TODO: Add cases for tasks, projects, etc.
	default:
		return responses.Error("UNKNOWN_ACTION", "The requested action is not supported")
	}
}
