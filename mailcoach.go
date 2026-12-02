// Package mailcoachmailer sends Laravel Go mail through Mailcoach.
package mailcoachmailer

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/mail"
)

// Config holds one named Mailcoach mailer's settings.
type Config struct {
	Name       string
	Domain     string
	Token      string
	APIBaseURL string
	Timeout    time.Duration
	// Transport replaces delivery, including delivery from the test command.
	Transport mail.Transport
}

// Package registers a named mailer and the test-mail command.
type Package struct {
	configure []func(*Config)
}

// New applies callbacks after reading MAILCOACH_* environment defaults.
// Registration does not change the application's default mailer.
func New(configure ...func(*Config)) *Package {
	return &Package{configure: configure}
}

// Register installs a fresh transport and command for each application.
func (p *Package) Register(app *laravel.Registrar) error {
	cfg := Config{
		Name:       "mailcoach",
		Domain:     app.Env().String("MAILCOACH_DOMAIN", ""),
		Token:      app.Env().String("MAILCOACH_API_TOKEN", ""),
		APIBaseURL: app.Env().String("MAILCOACH_API_BASE_URL", ""),
		Timeout:    10 * time.Second,
	}
	for _, change := range p.configure {
		change(&cfg)
	}
	if strings.TrimSpace(cfg.Name) == "" {
		return fmt.Errorf("mailcoach: mailer name is required")
	}
	transport := cfg.Transport
	if transport == nil {
		var err error
		transport, err = NewTransport(cfg)
		if err != nil {
			return err
		}
	}
	app.Mailer(cfg.Name, transport)
	app.Commands(&SendTestMail{mailerName: cfg.Name})
	return nil
}

// Options supplies Mailcoach metadata for mailables and notifications.
// Values must be JSON-serializable so queued mail can retain them.
type Options struct {
	MailName     string         `json:"mail_name,omitempty"`
	Replacements map[string]any `json:"replacements,omitempty"`
	Mailer       string         `json:"mailer,omitempty"`
	// Fake asks Mailcoach to record a fake send, but still makes an HTTP request.
	Fake bool `json:"fake,omitempty"`
}

// TransportOption identifies serialized Mailcoach options in queued mail.
func (Options) TransportOption() string { return "mailcoach.options" }

func endpoint(cfg Config) (string, error) {
	if strings.TrimSpace(cfg.Domain) == "" {
		return "", fmt.Errorf("mailcoach: domain is required")
	}
	if strings.TrimSpace(cfg.Token) == "" {
		return "", fmt.Errorf("mailcoach: API token is required")
	}
	if strings.ContainsFunc(cfg.Token, func(r rune) bool { return r < 32 || r == 127 }) {
		return "", fmt.Errorf("mailcoach: API token contains invalid header characters")
	}
	if cfg.Timeout <= 0 {
		return "", fmt.Errorf("mailcoach: timeout must be positive")
	}
	base := cfg.APIBaseURL
	if base == "" {
		if strings.ContainsAny(cfg.Domain, "/?#@:") {
			return "", fmt.Errorf("mailcoach: domain must be a hostname without a scheme, port or path")
		}
		base = "https://" + cfg.Domain
	}
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(base, "#") {
		return "", fmt.Errorf("mailcoach: API base URL must be an absolute HTTP(S) URL without credentials, query or fragment")
	}
	return strings.TrimRight(u.String(), "/") + "/api/transactional-mails/send", nil
}

var _ laravel.Package = (*Package)(nil)
