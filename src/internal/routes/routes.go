package routes

import (
	"net/http"

	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	"infraflow/src/internal/auth"
)

func RegisterRoutes(se *core.ServeEvent) {

	se.Router.GET("/infraflow/api/health", func(e *core.RequestEvent) error {
		return e.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	se.Router.GET("/", func(e *core.RequestEvent) error {
		return e.JSON(http.StatusOK, map[string]string{
			"name":"Infraflow",
			"version": "0.0.1",
		})
	})


	authGroup:= se.Router.Group("/api/auth")
	authGroup.POST("/login", auth.Login)
	authGroup.GET("/me", auth.Me).Bind(apis.RequireAuth())
	

	api := se.Router.Group("/api/v1")
	api.Bind(apis.RequireAuth())

	
	api.POST("/profile", handleUpdateProfile)
}



func handleUpdateProfile(e *core.RequestEvent) error {
	return e.NoContent(http.StatusNoContent)
}