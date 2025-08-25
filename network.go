package main

import (
	"github.com/pulumi/pulumi-docker/sdk/v4/go/docker"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func createNatsNetwork(ctx *pulumi.Context) (*docker.Network, error) {
	natsNetwork, err := docker.NewNetwork(ctx, appName, &docker.NetworkArgs{
		Name: pulumi.String(networkName),
	})
	if err != nil {
		return nil, err
	}
	return natsNetwork, nil
}
