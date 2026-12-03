package mailcoachmailer

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/httpclient"
	"go.laravel.com/mail"
)

// Transport delivers rendered email through Mailcoach's transactional API.
// Construct it with NewTransport. Its settings are immutable and app-scoped.
type Transport struct {
	endpoint string
	token    string
	timeout  time.Duration
}

// NewTransport validates settings without contacting Mailcoach.
// Set Timeout explicitly when constructing a transport outside New.
func NewTransport(cfg Config) (*Transport, error) {
	endpoint, err := endpoint(cfg)
	if err != nil {
		return nil, err
	}
	return &Transport{endpoint: endpoint, token: cfg.Token, timeout: cfg.Timeout}, nil
}

// Send uses the application's HTTP client, cancellation and test fakes.
// Only 200 and 204 mean acceptance. Rejections retain their status for queues.
func (t *Transport) Send(ctx context.Context, email *mail.Email) error {
	if len(email.Headers) != 0 || len(email.Tags) != 0 {
		return fmt.Errorf("mailcoach: custom headers and tags are unsupported, use Options for Mailcoach metadata")
	}
	options, _, err := email.Option[Options]()
	if err != nil {
		return err
	}
	body := map[string]any{
		"from": email.From.String(), "to": addresses(email.To),
		"cc": addresses(email.CC), "bcc": addresses(email.BCC),
		"reply_to": addresses(email.ReplyTo), "subject": email.Subject,
		"html": email.HTML, "text": email.Text,
	}
	attachments := make([]map[string]string, 0, len(email.Attachments))
	remaining := mail.AttachmentLimit
	for _, file := range email.Attachments {
		data, err := file.Read(ctx)
		if err != nil {
			return err
		}
		remaining -= len(data)
		if remaining < 0 {
			return fmt.Errorf("mailcoach: attachments exceed 25 MiB in total")
		}
		entry := map[string]string{
			"name": file.Name(), "content_type": file.ContentType(),
			"content": base64.StdEncoding.EncodeToString(data),
		}
		if id := file.ContentID(); id != "" {
			entry["content_id"] = "cid:" + id
		}
		attachments = append(attachments, entry)
	}
	body["attachments"] = attachments
	if options.MailName != "" {
		body["mail_name"] = options.MailName
	}
	if len(options.Replacements) != 0 {
		body["replacements"] = options.Replacements
	}
	if options.Mailer != "" {
		body["mailer"] = options.Mailer
	}
	if options.Fake {
		body["fake"] = "1"
	}
	response, err := httpclient.Token(t.token).AcceptJSON().Timeout(t.timeout).Retry(1).
		CheckRedirect(func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }).
		JSON(body).Post(ctx, t.endpoint)
	if err != nil {
		var rejected *httpclient.StatusError
		if !errors.As(err, &rejected) {
			return fmt.Errorf("mailcoach: couldn't send the email: %w", err)
		}
		response = rejected.Response
	}
	if response.Status != 200 && response.Status != 204 {
		return &mail.RejectedError{
			Provider: "Mailcoach", Status: response.Status,
			Err: &httpclient.StatusError{Response: response},
		}
	}
	return nil
}

func addresses(list []mail.Address) string {
	values := make([]string, len(list))
	for i, address := range list {
		values[i] = address.String()
	}
	return strings.Join(values, ",")
}

var _ mail.Transport = (*Transport)(nil)
