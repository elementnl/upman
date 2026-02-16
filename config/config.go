package config

import "time"

type Config struct {
	Checks  []Check `yaml:"checks"`
	Alerts  []Alert `yaml:"alerts"`
	Server  Server  `yaml:"server"`
	Storage Storage `yaml:"storage"`
	Log     Log     `yaml:"log"`
}

type Check struct {
	Name     string            `yaml:"name"`
	URL      string            `yaml:"url"`
	Type     string            `yaml:"type"`
	Host     string            `yaml:"host"`
	Interval time.Duration     `yaml:"interval"`
	Timeout  time.Duration     `yaml:"timeout"`
	Method   string            `yaml:"method"`
	Headers  map[string]string `yaml:"headers"`
	Body     string            `yaml:"body"`
	Expect   Expect            `yaml:"expect"`
	Tags     []string          `yaml:"tags"`
}

type Expect struct {
	Status       int    `yaml:"status"`
	BodyContains string `yaml:"body_contains"`
	BodyMatches  string `yaml:"body_matches"`
}

type Alert struct {
	Type     string            `yaml:"type"`
	URL      string            `yaml:"url"`
	Method   string            `yaml:"method"`
	Headers  map[string]string `yaml:"headers"`
	Template string            `yaml:"template"`
	After    int               `yaml:"after"`
	SMTPHost string            `yaml:"smtp_host"`
	SMTPPort int               `yaml:"smtp_port"`
	Username string            `yaml:"username"`
	Password string            `yaml:"password"`
	From     string            `yaml:"from"`
	To       []string          `yaml:"to"`
}

type Server struct {
	Port       int    `yaml:"port"`
	Host       string `yaml:"host"`
	Auth       string `yaml:"auth"`
	PublicPage bool   `yaml:"public_page"`
}

type Storage struct {
	Path      string        `yaml:"path"`
	Retention time.Duration `yaml:"retention"`
}

type Log struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}
