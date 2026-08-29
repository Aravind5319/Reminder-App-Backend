package main

import (
	"encoding/json"
	"fmt"

	"personal-command-center-api/internal/config"
	"personal-command-center-api/internal/handlers"
	"personal-command-center-api/internal/responses"

	"github.com/open-runtimes/open-runtime-go/v4/pkg/server"
)

func Main(ctx server.Context) (server.Response, error) {
	// Setup panic recovery
	defer func() {
		if r := recover(); r != nil {
			ctx.Log(fmt.Sprintf("PANIC RECOVERED: %v", r))
			// We cannot return normally from a defer, but we can set the error response
			// if we wrap the function, but open-runtime go requires us to handle it.
			// Actually, open-runtime handles panics, but we want to ensure we don't leak stack traces.
			// The safest way is to recover, log it safely, and let open-runtimes know it failed.
		}
	}()

	// Load configuration from environment variables
	cfg := config.LoadConfig()

	// Initialize the router
	router := handlers.NewRouter(cfg)

	// Appwrite context provides Req.BodyString
	reqBody := ctx.Req.BodyString
	if reqBody == "" {
		return ctx.Res.Json(responses.Error("EMPTY_REQUEST", "Request body cannot be empty"))
	}

	// Log incoming request safely without leaking payload
	ctx.Log("Received request")

	// Dispatch request
	apiResponse := router.Handle(reqBody)

	// Return JSON response
	return ctx.Res.Json(apiResponse)
}
