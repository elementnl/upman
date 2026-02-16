package config

import (
	"fmt"
	"net/url"
	"regexp"
)

func Validate(c *Config) error {
	if len(c.Checks) == 0 {
		return fmt.Errorf("at least one check is required")
	}

	checkNames := make(map[string]bool)
	for i, check := range c.Checks {
		if check.Name == "" {
			return fmt.Errorf("check %d: name is required", i)
		}

		if checkNames[check.Name] {
			return fmt.Errorf("check %d: duplicate check name '%s'", i, check.Name)
		}
		checkNames[check.Name] = true

		if check.Type != "http" && check.Type != "tcp" {
			return fmt.Errorf("check '%s': type must be 'http' or 'tcp'", check.Name)
		}

		if check.Type == "http" {
			if check.URL == "" {
				return fmt.Errorf("check '%s': url is required for http checks", check.Name)
			}
			if _, err := url.Parse(check.URL); err != nil {
				return fmt.Errorf("check '%s': invalid url: %w", check.Name, err)
			}
		}

		if check.Type == "tcp" {
			if check.Host == "" {
				return fmt.Errorf("check '%s': host is required for tcp checks", check.Name)
			}
		}

		if check.Expect.BodyMatches != "" {
			if _, err := regexp.Compile(check.Expect.BodyMatches); err != nil {
				return fmt.Errorf("check '%s': invalid body_matches regex: %w", check.Name, err)
			}
		}
	}

	for i, alert := range c.Alerts {
		if alert.Type == "" {
			return fmt.Errorf("alert %d: type is required", i)
		}

		if alert.Type == "webhook" {
			if alert.URL == "" {
				return fmt.Errorf("alert %d: url is required for webhook alerts", i)
			}
		}

		if alert.Type == "email" {
			if alert.SMTPHost == "" {
				return fmt.Errorf("alert %d: smtp_host is required for email alerts", i)
			}
			if alert.SMTPPort == 0 {
				return fmt.Errorf("alert %d: smtp_port is required for email alerts", i)
			}
			if alert.From == "" {
				return fmt.Errorf("alert %d: from is required for email alerts", i)
			}
			if len(alert.To) == 0 {
				return fmt.Errorf("alert %d: at least one 'to' address is required for email alerts", i)
			}
		}

		if alert.After < 1 {
			return fmt.Errorf("alert %d: after must be at least 1", i)
		}
	}

	if c.Log.Level != "" {
		validLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
		if !validLevels[c.Log.Level] {
			return fmt.Errorf("log.level must be one of: debug, info, warn, error")
		}
	}

	if c.Log.Format != "" {
		if c.Log.Format != "text" && c.Log.Format != "json" {
			return fmt.Errorf("log.format must be 'text' or 'json'")
		}
	}

	return nil
}
