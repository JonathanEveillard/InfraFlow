package client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
	"os"
	"infraflow/src/config"
)

type ProxmoxInfo struct{
	Version *proxmox.Version
	User *proxmox.User
}

func ProxmoxClient()(*ProxmoxInfo, error){
	config.LoadEnv()
	url:="https://" + os.Getenv("PROXMOX_URL") + ":8006/api2/json"
	user:= os.Getenv("PROXMOX_USER")
	password:= os.Getenv("PROXMOX_PASSWORD")

	ctx:= context.Background()
	credentials := proxmox.Credentials{
		Username: user,
		Password: password,
	}
	c := proxmox.NewClient(
		url, 
		proxmox.WithCredentials(&credentials),
		proxmox.WithInsecureSkipVerify(), // Temporary to test connection
	)
	versionInfo, err := c.Version(ctx)
	if err != nil {
		return nil, err
	}

	userInfo, err := c.User(ctx, user)
	if err != nil {
		return nil, err
	}


	return &ProxmoxInfo{
		Version: versionInfo,
		User:    userInfo,
	}, nil
}