package client

import(
	"testing"
)

func TestProxmoxClient(t *testing.T){
	info, err := ProxmoxClient()
	if err != nil {
		t.Fatalf("Failed to get proxmox: %v", err)
	}

	
	t.Logf("Version: %s | User ID: %s | Email: %s",
		info.Version.Release,
		info.User.UserID,
		info.User.Email,
	)
}