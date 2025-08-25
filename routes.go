package main

import "fmt"

const routePort = 6222

func getRoutes(totalReplicas, currentReplicaIndex int) []string {
	var routes []string
	for i := 0; i < totalReplicas; i++ {
		if i != currentReplicaIndex {
			routes = append(routes, fmt.Sprintf("nats://%s-%d:%d", appName, i, routePort))
		}
	}
	return routes
}
