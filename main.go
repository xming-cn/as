package main

import (
	"fmt"
	"log"
	"time"
)

const (
	Region                 = "us-east-1"
	DefaultSessionDuration = time.Hour
	FederationEndpoint     = "https://signin.aws.amazon.com/federation"
	Help                   = `Usage:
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
	roleConfig, method, err := ParseArguments()

	if err != nil {
		return fmt.Errorf("parse arguments: %w", err)
	}

	credentials, err := AssumeTo(roleConfig.ARN, roleConfig.Duration)
	if err != nil {
		return fmt.Errorf("assume role: %w", err)
	}

	fmt.Printf("Assume role '%v' (%v).\n", roleConfig.Alias, roleConfig.ARN)
	fmt.Printf("the credentials will expire on %v.\n", credentials.Expires)

	switch method {
	case "console":
		return AsConsole(roleConfig.ARN, credentials)
	case "aksk":
		return AsAKSK(roleConfig.ARN, credentials)
	case "assume":
		return AsAssume(roleConfig.ARN, credentials)
	default:
		return fmt.Errorf("unknown method: %s", method)
	}
}
