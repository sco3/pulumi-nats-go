package main

import (
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		containerNames, err := createNatsContainers(ctx)
		if err != nil {
			return err
		}

		ctx.Export("containerNames", containerNames)

		return nil
	})
}