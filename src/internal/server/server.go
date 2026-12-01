package server

import (
    "log"
    "github.com/pocketbase/pocketbase"
    "github.com/pocketbase/pocketbase/core"
    "infraflow/src/internal/routes"
)

func InitPocketBase(){
	app := pocketbase.New()

    app.OnServe().BindFunc(func(se *core.ServeEvent) error {
        routes.RegisterRoutes(se)
        return se.Next()
    })

    if err := app.Start(); err != nil {
        log.Fatal(err)
    }
}