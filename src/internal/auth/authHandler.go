package auth
import (
	"net/http"
	"github.com/pocketbase/pocketbase/core"
)

type loginRequest struct{
	Email string `json:"email"`
	Password string `json:"password"`
}

func Login(e *core.RequestEvent) error{
	var req loginRequest
	if err:= e.BindBody(&req); err!=nil{
		return e.BadRequestError("Invalid body request",err)
	}

	record, err := e.App.FindAuthRecordByEmail("users", req.Email)
	if err != nil || !record.ValidatePassword(req.Password) {
		return e.UnauthorizedError("Invalid credentials", nil)
	}

	token, err := record.NewAuthToken()
	if err != nil {
		return e.InternalServerError("Failed to generate token",err)
	}

	return e.JSON(http.StatusOK, map[string]any{
		"token":  token,
		"record": record,
	})
}

func Me(e *core.RequestEvent) error {
	return e.JSON(http.StatusOK, map[string]any{
		"id":         e.Auth.Id,
		"email":      e.Auth.Email(),
		"collection": e.Auth.Collection().Name,
	})
}