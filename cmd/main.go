package handler

import (
	"fmt"

	"openruntimes/handler/internal/config"
	"openruntimes/handler/internal/handlers"
	"openruntimes/handler/internal/responses"

	"github.com/open-runtimes/types-for-go/v4/openruntimes"
)

func Main(ctx openruntimes.Context) openruntimes.Response {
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

	// Appwrite context provides Req.Body as a string in v4 using BodyRaw()
	reqBody := ctx.Req.BodyRaw()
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
