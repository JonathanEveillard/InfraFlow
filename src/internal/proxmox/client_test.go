package proxmox

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

// Starts a fake Proxmox server and returns a Client pointed at it.
func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client, err := New(Config{
		BaseURL:     server.URL,
		TokenID:     "root@pam!test",
		TokenSecret: "secret",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return client
}

// ---------- New ----------

func TestNewRequiresFields(t *testing.T) {
	tests := []struct {
		name string
		cfg  Config
	}{
		{"missing BaseURL", Config{TokenID: "root@pam!test", TokenSecret: "s"}},
		{"missing TokenID", Config{BaseURL: "https://pve:8006", TokenSecret: "s"}},
		{"missing TokenSecret", Config{BaseURL: "https://pve:8006", TokenID: "root@pam!test"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := New(tt.cfg); err == nil {
				t.Error("expected an error, got nil")
			}
		})
	}
}

func TestNewDefaultTimeout(t *testing.T) {
	c, err := New(Config{
		BaseURL:     "https://pve:8006",
		TokenID:     "root@pam!test",
		TokenSecret: "s",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if c.http.Timeout != 30*time.Second {
		t.Errorf("timeout = %v, want 30s", c.http.Timeout)
	}
}

func TestNewBadCACert(t *testing.T) {
	_, err := New(Config{
		BaseURL:     "https://pve:8006",
		TokenID:     "root@pam!test",
		TokenSecret: "s",
		CACertPEM:   "not a certificate",
	})
	if err == nil {
		t.Error("expected an error for bad CACertPEM, got nil")
	}
}

// ---------- do ----------

func TestDoGetSendsQueryParams(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if got := r.URL.Query().Get("type"); got != "vm" {
			t.Errorf("query type = %q, want vm", got)
		}
		w.Write([]byte(`{"data":null}`))
	})

	params := url.Values{}
	params.Set("type", "vm")
	if err := client.do(context.Background(), "GET", "/cluster/resources", params, nil); err != nil {
		t.Fatalf("do: %v", err)
	}
}

func TestDoPostSendsFormBody(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if got := r.Header.Get("Content-Type"); got != "application/x-www-form-urlencoded" {
			t.Errorf("Content-Type = %q", got)
		}
		if r.URL.RawQuery != "" {
			t.Errorf("POST should not have a query string, got %q", r.URL.RawQuery)
		}
		r.ParseForm()
		if got := r.PostForm.Get("vmid"); got != "100" {
			t.Errorf("form vmid = %q, want 100", got)
		}
		w.Write([]byte(`{"data":"UPID:pve:00001234:task"}`))
	})

	params := url.Values{}
	params.Set("vmid", "100")
	var upid string
	if err := client.do(context.Background(), "POST", "/nodes/pve/qemu", params, &upid); err != nil {
		t.Fatalf("do: %v", err)
	}
	if upid != "UPID:pve:00001234:task" {
		t.Errorf("upid = %q", upid)
	}
}

func TestDoValidationError(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		w.Write([]byte(`{"errors":{"vmid":"invalid format"},"data":null}`))
	})

	err := client.do(context.Background(), "POST", "/nodes/pve/qemu", nil, nil)
	if !IsValidation(err) {
		t.Fatalf("IsValidation = false, err = %v", err)
	}

	apiErr, _ := asAPIError(err)
	if apiErr.Fields["vmid"] != "invalid format" {
		t.Errorf("Fields = %v", apiErr.Fields)
	}
}

func TestDoPermissionDenied(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(403)
	})

	err := client.do(context.Background(), "GET", "/nodes", nil, nil)
	if !IsPermissionDenied(err) {
		t.Errorf("IsPermissionDenied = false, err = %v", err)
	}
	if IsNotFound(err) {
		t.Error("IsNotFound should be false for a 403")
	}
}

// ---------- errors.go ----------

// Proxmox puts the real reason in the status line, which a test server
// can't easily fake, so we build the response by hand.
func TestErrorHelpersFromMessage(t *testing.T) {
	tests := []struct {
		status     string
		wantFound  bool
		wantLocked bool
		wantMsg    string
	}{
		{"500 Configuration file 'nodes/pve/qemu-server/100.conf' does not exist", true, false,
			"Configuration file 'nodes/pve/qemu-server/100.conf' does not exist"},
		{"500 VM is locked (backup)", false, true, "VM is locked (backup)"},
		{"500 can't lock file '/var/lock/qemu-server/lock-100.conf' - got timeout", false, true,
			"can't lock file '/var/lock/qemu-server/lock-100.conf' - got timeout"},
		{"404 Not Found", true, false, "Not Found"},
	}

	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			resp := &http.Response{StatusCode: statusCode(tt.status), Status: tt.status}
			apiErr := newAPIError(resp, nil)

			if apiErr.Message != tt.wantMsg {
				t.Errorf("Message = %q, want %q", apiErr.Message, tt.wantMsg)
			}
			if got := IsNotFound(apiErr); got != tt.wantFound {
				t.Errorf("IsNotFound = %v, want %v", got, tt.wantFound)
			}
			if got := IsLocked(apiErr); got != tt.wantLocked {
				t.Errorf("IsLocked = %v, want %v", got, tt.wantLocked)
			}
		})
	}
}

func TestHelpersIgnoreOtherErrors(t *testing.T) {
	err := errors.New("network is down")
	if IsNotFound(err) || IsPermissionDenied(err) || IsValidation(err) || IsLocked(err) {
		t.Error("helpers should return false for non-API errors")
	}
	if IsNotFound(nil) {
		t.Error("IsNotFound(nil) should be false")
	}
}

// statusCode reads the number at the start of a status like "500 ...".
func statusCode(status string) int {
	code := 0
	for _, ch := range status[:3] {
		code = code*10 + int(ch-'0')
	}
	return code
}

// ---------- types.go ----------

func TestFlexInt(t *testing.T) {
	tests := []struct {
		input string
		want  FlexInt
	}{
		{`1`, 1},
		{`"1"`, 1},
		{`""`, 0},
		{`null`, 0},
		{`8589934592`, 8589934592}, // 8 GiB in bytes, needs int64
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			var v struct {
				N FlexInt `json:"n"`
			}
			if err := json.Unmarshal([]byte(`{"n":`+tt.input+`}`), &v); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}
			if v.N != tt.want {
				t.Errorf("got %d, want %d", v.N, tt.want)
			}
		})
	}
}

func TestFlexIntInvalid(t *testing.T) {
	var v struct {
		N FlexInt `json:"n"`
	}
	if err := json.Unmarshal([]byte(`{"n":"abc"}`), &v); err == nil {
		t.Error("expected an error for \"abc\", got nil")
	}
}

func TestFlexBool(t *testing.T) {
	tests := []struct {
		input string
		want  FlexBool
	}{
		{`1`, true},
		{`"1"`, true},
		{`true`, true},
		{`0`, false},
		{`"0"`, false},
		{`false`, false},
		{`""`, false},
		{`null`, false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			var v struct {
				B FlexBool `json:"b"`
			}
			if err := json.Unmarshal([]byte(`{"b":`+tt.input+`}`), &v); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}
			if v.B != tt.want {
				t.Errorf("got %v, want %v", v.B, tt.want)
			}
		})
	}
}

func TestFlexBoolInvalid(t *testing.T) {
	var v struct {
		B FlexBool `json:"b"`
	}
	if err := json.Unmarshal([]byte(`{"b":"yes"}`), &v); err == nil {
		t.Error("expected an error for \"yes\", got nil")
	}
}

// ---------- cluster.go ----------

func TestVersion(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/version" {
			t.Errorf("path = %s, want /version", r.URL.Path)
		}
		want := "PVEAPIToken=root@pam!test=secret"
		if got := r.Header.Get("Authorization"); got != want {
			t.Errorf("Authorization = %q, want %q", got, want)
		}
		w.Write([]byte(`{"data":{"version":"8.2.4","release":"8.2","repoid":"abc123"}}`))
	})

	v, err := client.Version(context.Background())
	if err != nil {
		t.Fatalf("Version: %v", err)
	}
	if v.Version != "8.2.4" || v.Release != "8.2" || v.RepoID != "abc123" {
		t.Errorf("got %+v", v)
	}
}