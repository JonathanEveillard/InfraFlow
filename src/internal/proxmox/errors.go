package proxmox

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type APIError struct {
	StatusCode int
	Message string 
	Fields map[string]string
}

// Creates a new APIError from an HTTP response
func (e *APIError) Error() string {
	if len(e.Fields) == 0 {
		return fmt.Sprintf("proxmox: %d: %s, %v", e.StatusCode, e.Message, e.Fields)
	}
	return fmt.Sprintf("proxmox: %d: %s", e.StatusCode, e.Message)
}

/*
	resp.Status looks like "500 VM 100 not running", so remove the number to get cleaner message "VM 100 not running"
	On 400 errors Proxmox sends {"errors": {"field": "what's wrong"}}
*/
func newAPIError(resp *http.Response, body []byte) *APIError {
	
	message := strings.TrimPrefix(resp.Status, strconv.Itoa(resp.StatusCode)+" ")
	if message == "" {
		message = http.StatusText(resp.StatusCode)
	}

	var parsed struct {
		Errors map[string]string `json:"errors"`
	}
	json.Unmarshal(body, &parsed)

	return &APIError{
		StatusCode: resp.StatusCode,
		Message:    message,
		Fields:     parsed.Errors,
	}
}

func asAPIError(err error) (*APIError, bool) {
	var apiErr *APIError
	ok := errors.As(err, &apiErr)
	return apiErr, ok
}

func IsNotFound(err error) bool {
	apiErr, ok := asAPIError(err)
	if !ok {
		return false
	}
	msg := strings.ToLower(apiErr.Message)
	return apiErr.StatusCode == 404 ||
		strings.Contains(msg, "does not exist") ||
		strings.Contains(msg, "not found")
}

func IsPermissionDenied(err error) bool {
	apiErr, ok := asAPIError(err)
	return ok && apiErr.StatusCode == 403
}

func IsValidation(err error) bool {
	apiErr, ok := asAPIError(err)
	return ok && apiErr.StatusCode == 400
}

func IsLocked(err error) bool {
	apiErr, ok := asAPIError(err)
	if !ok {
		return false
	}
	msg := strings.ToLower(apiErr.Message)
	return strings.Contains(msg, "locked") || strings.Contains(msg, "can't lock")
}