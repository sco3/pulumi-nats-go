package main

const (
	numReplicas = 3
	appName     = "nats"
	natsImage   = "docker.io/nats:2.11.8-alpine3.22"
	networkName = "nats-net"
)

type natsCredentials struct {
	Username string
	Password string
}

var natsConfig = struct {
	Admin   natsCredentials
	Cluster natsCredentials
}{
	Admin: natsCredentials{
		Username: "admin",
		Password: "admin-password",
	},
	Cluster: natsCredentials{
		Username: "cluster-user",
		Password: "cluster-password",
	},
}
