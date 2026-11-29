package main

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
)

type federationSession struct {
	AccessKeyID     string `json:"sessionId"`
	SecretAccessKey string `json:"sessionKey"`
	SessionToken    string `json:"sessionToken"`
}

func AsConsole(targetRoleArn string, credentials aws.Credentials) error {
	httpClient := &http.Client{
		Timeout: 15 * time.Second,
	}
	token, err := getSigninToken(context.Background(), httpClient, credentials)
	if err != nil {
		return fmt.Errorf("Failed to get signin token: %v", err)
	}

	u, err := url.Parse(FederationEndpoint)
	if err != nil {
		return fmt.Errorf("Failed to parse federation endpoint: %v", err)
	}
	q := u.Query()
	q.Set("Action", "login")
	q.Set("Destination", fmt.Sprintf("https://%v.console.aws.amazon.com/", Region))
	q.Set("SigninToken", token)
	u.RawQuery = q.Encode()

	loginURL := u.String()

	fmt.Println(loginURL)
	return nil
}

func AsAKSK(targetRoleArn string, credentials aws.Credentials) error {
	fmt.Printf("Role: %s\n", targetRoleArn[13:])
	fmt.Printf("Access Key: %v\nSecret Key: %v\nSession Token: %v\n",
		credentials.AccessKeyID, credentials.SecretAccessKey, credentials.SessionToken)
	fmt.Printf("Expiration: %s\n", credentials.Expires.Local().Format("2006-01-02 15:04:05 MST"))
	return nil
}

func AsAssume(targetRoleArn string, credentials aws.Credentials) error {
	err := UpdateProfile(credentials)
	if err != nil {
		return fmt.Errorf("Failed to update profile: %v", err)
	}
	if os.Getenv("AWS_DEFAULT_PROFILE") == "as" {
		fmt.Printf("You are now using \"%v\".\n", targetRoleArn[13:])
	} else {
		fmt.Printf("Execute '$env:AWS_DEFAULT_PROFILE=\"as\"' to switch role as \"%v\".\n", targetRoleArn[13:])
	}
	fmt.Printf("Expiration: %s\n", credentials.Expires.Local().Format("2006-01-02 15:04:05 MST"))
	return nil
}
