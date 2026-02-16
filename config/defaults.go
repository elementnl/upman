package config

import "time"

func ApplyDefaults(c *Config) {
	if c.Server.Port == 0 {
		c.Server.Port = 8080
	}
	if c.Server.Host == "" {
		c.Server.Host = "0.0.0.0"
	}

	if c.Storage.Path == "" {
		c.Storage.Path = "upman.db"
	}
	if c.Storage.Retention == 0 {
		c.Storage.Retention = 30 * 24 * time.Hour
	}

	if c.Log.Level == "" {
		c.Log.Level = "info"
	}
	if c.Log.Format == "" {
		c.Log.Format = "text"
	}

	for i := range c.Checks {
		check := &c.Checks[i]

		if check.Interval == 0 {
			check.Interval = time.Minute
		}
		if check.Timeout == 0 {
			check.Timeout = 10 * time.Second
		}

		if check.Type == "" {
			if check.URL != "" {
				check.Type = "http"
			} else if check.Host != "" {
				check.Type = "tcp"
			}
		}

		if check.Type == "http" && check.Method == "" {
			check.Method = "GET"
		}
	}

	for i := range c.Alerts {
		alert := &c.Alerts[i]
		if alert.After == 0 {
			alert.After = 1
		}
		if alert.Method == "" {
			alert.Method = "POST"
		}
	}
}
