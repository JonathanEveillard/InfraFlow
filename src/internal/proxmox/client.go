package proxmox

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"context"
)

type Config struct {
	BaseURL            string
	TokenID            string
	TokenSecret        string
	InsecureSkipVerify bool
	CACertPEM          string
	Timeout            time.Duration
}

type Client struct {
	baseURL    string
	authHeader string
	http       *http.Client
}

// Builds a new proxmox client with configuration.
func New(cfg Config) (*Client, error) {
	if cfg.BaseURL == "" {
		return nil, errors.New("BaseURL is required")
	}
	if cfg.TokenID == "" {
		return nil, errors.New("TokenID is required")
	}
	if cfg.TokenSecret == "" {
		return nil, errors.New("TokenSecret is required")
	}

	// Default Timeout
	if cfg.Timeout == 0 {
		cfg.Timeout = 30 * time.Second
	}

	// TLS settings
	tlsConfig := &tls.Config{
		InsecureSkipVerify: cfg.InsecureSkipVerify,
	}
	if cfg.CACertPEM != "" {
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM([]byte(cfg.CACertPEM)) {
			return nil, errors.New("could not read CACertPEM")
		}
		tlsConfig.RootCAs = pool
	}

	httpClient := &http.Client{
		Timeout: cfg.Timeout,
		Transport: &http.Transport{
			TLSClientConfig: tlsConfig,
		},
	}

	client := &Client{
		baseURL:    strings.TrimRight(cfg.BaseURL, "/"),
		authHeader: "PVEAPIToken=" + cfg.TokenID + "=" + cfg.TokenSecret,
		http:       httpClient,
	}
	return client, nil
}

/*
    Perform HTTP request to proxmox API
    GET/DELETE: params passed by query
    POST/PUT: params passed by body
*/
func (c *Client) do(ctx context.Context, method, path string, params url.Values, out interface{}) error {
	fullURL := c.baseURL + path

	var body io.Reader
	if method == "GET" || method == "DELETE" {
		if len(params) > 0 {
			fullURL += "?" + params.Encode()
		}
	} else {
		body = strings.NewReader(params.Encode())
	}

	req, err := http.NewRequestWithContext(ctx,method, fullURL, body)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", c.authHeader)
	if method == "POST" || method == "PUT" {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	resBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return newAPIError(resp, resBody)
	}

	var wrapper struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(resBody, &wrapper); err != nil {
		return err
	}

	if out == nil || len(wrapper.Data) == 0 {
		return nil
	}
	return json.Unmarshal(wrapper.Data, out)
}