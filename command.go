package mailcoachmailer

import (
	"context"
	"flag"
	"fmt"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/mail"
)

// SendTestMail sends a test through the package's registered named mailer.
// Applications may replace this command by registering the same name.
type SendTestMail struct {
	mailerName string
	from       string
	to         string
	mailer     string
}

func (*SendTestMail) Name() string { return "mailcoach-mailer:send-test" }

func (*SendTestMail) Description() string { return "Send a test mail through Mailcoach" }

func (s *SendTestMail) Flags(flags *flag.FlagSet) {
	flags.StringVar(&s.from, "from", "", "Sender email address")
	flags.StringVar(&s.to, "to", "", "Recipient email address")
	flags.StringVar(&s.mailer, "mailer", "", "Named Mailcoach mailer")
}

func (s *SendTestMail) Run(ctx context.Context, c *console.Console) error {
	cfg := config.From(ctx)
	name := s.mailer
	if name == "" {
		name = cfg.Mail.Mailer
	}
	if name != s.mailerName {
		return fmt.Errorf("mailcoach: mailer %q is not this package's configured Mailcoach mailer %q", name, s.mailerName)
	}
	from := mail.Addr(cfg.Mail.FromAddress, cfg.Mail.FromName)
	if s.from != "" {
		from = mail.Addr(s.from)
	}
	to := s.to
	if to == "" {
		var err error
		to, err = c.Ask(ctx, "To which email address should we send a test?", console.Default(cfg.Mail.FromAddress))
		if err != nil {
			return err
		}
	}
	c.Warn("Sending test email...")
	err := mail.Use(name).To(mail.Addr(to)).Send(ctx, mail.Message{
		From: from, Subject: "This is a test mail from Mailcoach",
		HTML: "<p>Your Mailcoach transport is working.</p>",
		Text: "Your Mailcoach transport is working.",
	})
	if err != nil {
		return err
	}
	c.Infof("A test mail has been sent, please check if it arrived at %s.", to)
	return nil
}
