# Send transactional mail using Mailcoach in Laravel Go

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-mailcoach-mailer-go?style=flat-square)](https://github.com/spatie/laravel-mailcoach-mailer-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-mailcoach-mailer-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-mailcoach-mailer-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-mailcoach-mailer-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-mailcoach-mailer-go)

[Mailcoach](https://mailcoach.app) is an affordable platform for all things mail. It can send campaigns to lists of any size. It also provides flexible email automation to set up drip campaigns and more.

You can also use Mailcoach to send transactional mails. This package contains a driver so you can send any Laravel Go mailable through Mailcoach.

```go
func sendOrder(ctx context.Context) error {
    return mail.To(mail.Addr("john@example.com")).Send(ctx, OrderShipped{})
}
```

On [mailcoach.app](https://mailcoach.app), you can see an archive of sent mails. If you activated the feature, you can also see the opens and clicks of all transactional mails. It's also possible to resend any transactional mail straight from the Mailcoach UI.

You can create email templates on Mailcoach and use those templates in your app. Marketeers can write mails without a developer needing to make code changes.

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-mailcoach-mailer-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-mailcoach-mailer-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

```sh
go get github.com/spatie/laravel-mailcoach-mailer-go@v0.1.1
```

Install the package explicitly in `bootstrap/app.go`:

```go
import (
    "github.com/spatie/laravel-mailcoach-mailer-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{ mailcoachmailer.New() },
    }
}
```

Configure your Mailcoach domain and transactional API token:

```dotenv
MAIL_MAILER=mailcoach
MAILCOACH_DOMAIN=your-domain.mailcoach.app
MAILCOACH_API_TOKEN=your-transactional-api-token
```

Adding the module alone does not activate it. Registration does not change the default mailer, so set `MAIL_MAILER` or use `mail.Use("mailcoach")` explicitly.

## Usage

```go
func (OrderShipped) Build() mail.Message {
    return mail.Message{
        Options: []mail.TransportOption{mailcoachmailer.Options{
            MailName: "order-shipped",
            Replacements: map[string]any{"order_number": 42},
        }},
    }
}
```

Use a native `mail.Message` with HTML, text, views and attachments for regular mail. For saved templates, attach `Options` to your mailable or notification. `Mailer` selects Mailcoach's sending mailer and `Fake` asks Mailcoach to record a fake send. A fake send still makes an HTTP request.

Each send makes one HTTP attempt and never follows redirects. Application-wide HTTP retries do not resend mail inside a single delivery attempt. Laravel's queued-mail retry policy still applies.

Callbacks passed to `New(func(cfg *mailcoachmailer.Config) { ... })` override environment defaults. Configure `Name`, `Domain`, `Token`, `APIBaseURL` and `Timeout`, or supply a replacement `mail.Transport` in `cfg.Transport`.

### Custom API base URL

By default, mails are sent to `https://{domain}/api/transactional-mails/send`. For self-hosted installations, set `MAILCOACH_API_BASE_URL` to an absolute HTTP or HTTPS URL, such as `http://mailcoach-service:8080` or `https://internal.example.com/mailcoach`. A port and path prefix are optional. Do not include `/api/transactional-mails/send`, a query string, or a fragment. The transport appends the endpoint and removes trailing slashes.

The override takes precedence over `Domain`, but `Domain` and `Token` remain required. An empty override keeps the default HTTPS URL. Use HTTP only on a trusted network because the token and mail content are sent without TLS encryption.

## Documentation

See the [documentation](https://spatie.be/docs/laravel-mailcoach-mailer-go/v1/introduction).

## Testing

```sh
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/laravel-mailcoach-mailer-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
