package handler

import (
	"fmt"

	"openruntimes/handler/internal/config"
	"openruntimes/handler/internal/handlers"
	"openruntimes/handler/internal/responses"

	"github.com/open-runtimes/types-for-go/v4/openruntimes"
)

func Main(ctx openruntimes.Context) (res openruntimes.Response) {
	// Setup panic recovery
	defer func() {
		if r := recover(); r != nil {
			ctx.Log(fmt.Sprintf("PANIC RECOVERED: %v", r))
			res = ctx.Res.Json(responses.Error("INTERNAL_ERROR", fmt.Sprintf("Critical error: %v", r)))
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
	ctx.Log("Dispatching action based on payload...")
	apiResponse := router.Handle(reqBody)

	if !apiResponse.Success {
		ctx.Log("Function encountered an error:")
		if apiResponse.Error != nil {
			ctx.Log(apiResponse.Error.Code + ": " + apiResponse.Error.Message)
		}
	} else {
		ctx.Log("Function executed successfully.")
	}

	// Return JSON response
	return ctx.Res.Json(apiResponse)
}
