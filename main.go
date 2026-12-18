package handler

import (
	"fmt"
	"strings"

	"openruntimes/handler/internal/config"
	"openruntimes/handler/internal/handlers"
	"openruntimes/handler/internal/responses"

	"github.com/open-runtimes/types-for-go/v4/openruntimes"
)

func getHeaderIgnoreCase(headers map[string]string, key string) string {
	for k, v := range headers {
		if strings.EqualFold(strings.TrimSpace(k), key) {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func Main(ctx openruntimes.Context) (res openruntimes.Response) {
	// Setup panic recovery
	defer func() {
		if r := recover(); r != nil {
			ctx.Log(fmt.Sprintf("PANIC RECOVERED: %v", r))
			res = ctx.Res.Json(responses.Error("INTERNAL_ERROR", "An internal server error occurred"))
		}
	}()

	// Load configuration from environment variables
	cfg := config.LoadConfig()

	// Initialize the router
	router := handlers.NewRouter(cfg)

	reqBody := ctx.Req.BodyRaw()
	authCtx := handlers.RequestContext{
		Trigger:        getHeaderIgnoreCase(ctx.Req.Headers, "x-appwrite-trigger"),
		VerifiedUserID: getHeaderIgnoreCase(ctx.Req.Headers, "x-appwrite-user-id"),
	}

	// Log incoming request safely without leaking payload
	ctx.Log("Received request")

	// Dispatch request
	ctx.Log("Dispatching action based on payload...")
	apiResponse := router.HandleWithContext(reqBody, authCtx)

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
