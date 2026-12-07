package main

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

func AssumeTo(targetRoleArn string, duration time.Duration) (aws.Credentials, error) {
	cfg, err := config.LoadDefaultConfig(
		context.Background(),
		config.WithSharedConfigProfile("default"),
	)
	if err != nil {
		return aws.Credentials{}, fmt.Errorf("Failed to load SDK config: %v", err)
	}
	stsClient := sts.NewFromConfig(cfg)

	credentials, err := stsClient.AssumeRole(context.Background(), &sts.AssumeRoleInput{
		RoleArn:         aws.String(targetRoleArn),
		RoleSessionName: aws.String("As"),
		DurationSeconds: aws.Int32(int32(duration.Seconds())),
	})
	if err != nil {
		return aws.Credentials{}, fmt.Errorf("Failed to assume role: %v", err)
	}

	c := aws.Credentials{
		AccessKeyID:     aws.ToString(credentials.Credentials.AccessKeyId),
		SecretAccessKey: aws.ToString(credentials.Credentials.SecretAccessKey),
		SessionToken:    aws.ToString(credentials.Credentials.SessionToken),
		Expires:         *credentials.Credentials.Expiration,
	}

	return c, nil
}

func getSigninToken(ctx context.Context, client *http.Client, credentials aws.Credentials) (string, error) {
	session := federationSession{
		AccessKeyID:     credentials.AccessKeyID,
		SecretAccessKey: credentials.SecretAccessKey,
		SessionToken:    credentials.SessionToken,
	}

	sessionJSON, err := json.Marshal(session)
	if err != nil {
		return "", fmt.Errorf("Marshal request: %w", err)
	}

	data := url.Values{}
	data.Set("Action", "getSigninToken")
	data.Set("Session", string(sessionJSON))

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		FederationEndpoint,
		strings.NewReader(data.Encode()),
	)
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("get signin token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// return "", fmt.Errorf("federation endpoint returned HTTP %d", resp.StatusCode)
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf(
			"federation endpoint returned HTTP %s: %s",
			resp.Status, string(body),
		)
	}

	var result struct {
		SigninToken string `json:"SigninToken"`
	}

	if err := json.UnmarshalRead(resp.Body, &result); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}

	return result.SigninToken, nil
}
