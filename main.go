package main

import (
	"fmt"
	"log"
)

const (
	Region             = "us-east-1"
	FederationEndpoint = "https://signin.aws.amazon.com/federation"
	Help               = `Usage:
  as              Interactive mode
  as console      Open AWS Console
  as aksk         Get temporary credentials
  as assume       Update AWS profile
  as help         Show this help`
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	targetRoleArn, method, err := ParseArguments()

	if err != nil {
		return fmt.Errorf("parse arguments: %w", err)
	}

	credentials, err := AssumeTo(targetRoleArn)
	if err != nil {
		return fmt.Errorf("assume role: %w", err)
	}

	switch method {
	case "console":
		return AsConsole(targetRoleArn, credentials)
	case "aksk":
		return AsAKSK(targetRoleArn, credentials)
	case "assume":
		return AsAssume(targetRoleArn, credentials)
	default:
		return fmt.Errorf("unknown method: %s", method)
	}
}
