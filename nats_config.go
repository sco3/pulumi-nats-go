package main

import (
	"encoding/json"
	"fmt"
)

type natsServerConfig struct {
	Listen        string              `json:"listen"`
	HTTP          string              `json:"http"`
	ServerName    string              `json:"server_name"`
	Jetstream     jetstreamConfig     `json:"jetstream"`
	Authorization authorizationConfig `json:"authorization"`
	Cluster       *clusterConfig      `json:"cluster,omitempty"`
}

type jetstreamConfig struct {
	StoreDir string `json:"store_dir"`
}

type authorizationConfig struct {
	Users []user `json:"users"`
}

type user struct {
	User        string      `json:"user"`
	Password    string      `json:"password"`
	Permissions permissions `json:"permissions"`
}

type permissions struct {
	Publish   interface{} `json:"publish"`
	Subscribe interface{} `json:"subscribe"`
}

type clusterConfig struct {
	Name   string   `json:"name"`
	Listen string   `json:"listen"`
	Routes []string `json:"routes"`
}

func generateNatsConfig(i, numReplicas int) (string, error) {
	config := natsServerConfig{
		Listen:     "0.0.0.0:4222",
		HTTP:       "0.0.0.0:8222",
		ServerName: fmt.Sprintf("%s-%d", appName, i),
		Jetstream: jetstreamConfig{
			StoreDir: "/data/jetstream",
		},
		Authorization: authorizationConfig{
			Users: []user{
				{
					User:     natsConfig.Admin.Username,
					Password: natsConfig.Admin.Password,
					Permissions: permissions{
						Publish:   ">",
						Subscribe: ">",
					},
				},
				{
					User:     natsConfig.Cluster.Username,
					Password: natsConfig.Cluster.Password,
					Permissions: permissions{
						Publish:   map[string]string{"deny": ">"},
						Subscribe: map[string]string{"deny": ">"},
					},
				},
			},
		},
	}

	if numReplicas > 1 {
		config.Cluster = &clusterConfig{
			Name:   "test-nats-cluster",
			Listen: "0.0.0.0:6222",
			Routes: getRoutes(numReplicas, i),
		}
	}

	configBytes, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return "", err
	}
	return string(configBytes), nil
}
