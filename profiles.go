package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"gopkg.in/ini.v1"
)

type RoleConfig struct {
	Alias    string
	ARN      string        `ini:"arn"`
	Duration time.Duration `ini:"duration"`
}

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

func LoadRoles() ([]RoleConfig, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("get user home dir: %w", err)
	}

	path := filepath.Join(home, ".aws", "as")
	cfg, err := ini.Load(path)
	if err != nil {
		return nil, fmt.Errorf("load role config %q: %w", path, err)
	}

	res := make([]RoleConfig, 0)
	var errs []error

	for _, section := range cfg.Sections() {
		name := section.Name()
		if name == ini.DefaultSection {
			continue
		}

		arnKey, err := section.GetKey("arn")
		if err != nil || strings.TrimSpace(arnKey.String()) == "" {
			errs = append(errs, fmt.Errorf("role %q: missing arn", name))
			continue
		}

		duration := time.Hour
		if section.HasKey("duration") {
			d, err := section.Key("duration").Duration()
			if err != nil || d <= 0 {
				errs = append(errs, fmt.Errorf("role %q: invalid duration %q", name, section.Key("duration").String()))
				continue
			}
			duration = d
		}

		res = append(res, RoleConfig{
			Alias:    name,
			ARN:      strings.TrimSpace(arnKey.String()),
			Duration: duration,
		})
	}

	if err := errors.Join(errs...); err != nil {
		return nil, err
	}

	return res, nil
}
