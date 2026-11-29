package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"charm.land/huh/v2"
	"github.com/aws/aws-sdk-go-v2/aws"
	"gopkg.in/ini.v1"
)

func UpdateProfile(creds aws.Credentials) error {
	path, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	filePath := filepath.Join(path, ".aws", "credentials")

	cfg, err := ini.Load(filePath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	section := cfg.Section("as")
	section.Key("aws_access_key_id").SetValue(creds.AccessKeyID)
	section.Key("aws_secret_access_key").SetValue(creds.SecretAccessKey)
	section.Key("aws_session_token").SetValue(creds.SessionToken)
	section.Key("region").SetValue(Region)

	return cfg.SaveToIndent(filePath, "")
}

func LoadRoles() ([]huh.Option[string], error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	path := filepath.Join(home, ".aws", "as")

	cfg, err := ini.Load(path)
	if err != nil {
		return nil, fmt.Errorf("load role config: %w", err)
	}

	section := cfg.Section("roles")
	keys := section.Keys()

	options := make([]huh.Option[string], 0, len(keys))

	for _, key := range keys {
		arn := strings.TrimSpace(key.Value())
		if arn == "" {
			continue
		}

		options = append(options, huh.NewOption(key.Name(), arn))
	}

	if len(options) == 0 {
		return nil, fmt.Errorf("no roles configured in %s", path)
	}

	return options, nil
}
