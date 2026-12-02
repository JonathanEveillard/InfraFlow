package proxmox

import "context"

type VersionInfo struct {
	Version string `json:"version"`
	Release string `json:"release"`
	RepoID  string `json:"repoid"`
}

func (c *Client) Version(ctx context.Context) (*VersionInfo, error) {
	var v VersionInfo
	if err := c.do(ctx, "GET", "/version", nil, &v); err != nil {
		return nil, err
	}
	return &v, nil
}