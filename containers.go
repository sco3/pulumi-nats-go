package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/pulumi/pulumi-docker/sdk/v4/go/docker"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func createNatsContainers(ctx *pulumi.Context) (pulumi.StringArrayOutput, error) {
	natsNetwork, err := createNatsNetwork(ctx)
	if err != nil {
		return pulumi.StringArrayOutput{}, err
	}

	var containerNames pulumi.StringArray

	for i := 0; i < numReplicas; i++ {
		configContent, err := generateNatsConfig(i, numReplicas)
		if err != nil {
			return pulumi.StringArrayOutput{}, err
		}

		cwd, err := os.Getwd()
		if err != nil {
			return pulumi.StringArrayOutput{}, err
		}

		configPath := filepath.Join(cwd, "..", "pulumi-nats", "nats-config", fmt.Sprintf("%d", i), "nats.conf")
		if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
			return pulumi.StringArrayOutput{}, err
		}
		if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
			return pulumi.StringArrayOutput{}, err
		}

		dataPath := filepath.Join(cwd, "..", "pulumi-nats", "nats-data", fmt.Sprintf("%d", i))
		if err := os.MkdirAll(dataPath, 0755); err != nil {
			return pulumi.StringArrayOutput{}, err
		}

		containerName := fmt.Sprintf("%s-%d", appName, i)
		container, err := docker.NewContainer(ctx, containerName, &docker.ContainerArgs{
			Image:   pulumi.String(natsImage),
			Name:    pulumi.String(containerName),
			Restart: pulumi.String("always"),
			NetworksAdvanced: docker.ContainerNetworksAdvancedArray{
				docker.ContainerNetworksAdvancedArgs{
					Name: natsNetwork.Name,
				},
			},
			Command: pulumi.StringArray{
				pulumi.String("nats-server"),
				pulumi.String("-c"),
				pulumi.String("/etc/nats/nats.conf"),
			},
			Volumes: docker.ContainerVolumeArray{
				docker.ContainerVolumeArgs{
					HostPath:      pulumi.String(dataPath),
					ContainerPath: pulumi.String("/data"),
				},
				docker.ContainerVolumeArgs{
					HostPath:      pulumi.String(configPath),
					ContainerPath: pulumi.String("/etc/nats/nats.conf"),
				},
			},
			Ports: docker.ContainerPortArray{
				docker.ContainerPortArgs{
					Internal: pulumi.Int(4222),
					External: pulumi.Int(4222 + i),
				},
				docker.ContainerPortArgs{
					Internal: pulumi.Int(8222),
					External: pulumi.Int(8222 + i),
				},
			},
		})
		if err != nil {
			return pulumi.StringArrayOutput{}, err
		}
		containerNames = append(containerNames, container.Name)
	}

	return containerNames.ToStringArrayOutput(), nil
}
