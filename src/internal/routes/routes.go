package routes

import (
	"net/http"

	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	"infraflow/src/internal/auth"
)

// -- ROUTE HELPER FUNC --  

func RegisterRoutes(se *core.ServeEvent) {

	// Public routes
	se.Router.GET("/infraflow/api/health", func(e *core.RequestEvent) error {
		return e.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	se.Router.GET("/", func(e *core.RequestEvent) error {
		return e.JSON(http.StatusOK, map[string]string{
			"name":"Infraflow",
			"version": "0.0.1",
		})
	})


	// Auth routes (internal/auth)
	authGroup:= se.Router.Group("/api/auth")
	authGroup.POST("/login", auth.Login)
	authGroup.GET("/me", auth.Me).Bind(apis.RequireAuth())
	

	// Grouped protected routes
	api := se.Router.Group("/api/v1")
	api.Bind(apis.RequireAuth())

	
	api.POST("/profile", handleUpdateProfile)
}


// -- ROUTES -- 


func handleUpdateProfile(e *core.RequestEvent) error {
	// Your update logic here
	return e.NoContent(http.StatusNoContent)
}