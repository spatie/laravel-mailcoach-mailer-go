---
title: Installation and setup
weight: 2
---

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

```sh
go get github.com/spatie/laravel-mailcoach-mailer-go@v0.1.1
```

Install the package explicitly in `bootstrap/app.go`:

```go
import (
    mailcoachmailer "github.com/spatie/laravel-mailcoach-mailer-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{mailcoachmailer.New()},
    }
}
```

In your `.env` file, configure the Mailcoach domain and transactional API token:

```dotenv
MAIL_MAILER=mailcoach
MAIL_FROM_ADDRESS=hello@example.com
MAIL_FROM_NAME=Your application
MAILCOACH_DOMAIN=your-domain.mailcoach.app
MAILCOACH_API_TOKEN=your-transactional-api-token
```

Set `MAIL_MAILER` to `mailcoach`, or select the mailer with `mail.Use("mailcoach")` for individual sends.

## Custom API base URL

By default, mails are sent to `https://{domain}/api/transactional-mails/send`. For self-hosted installations, you can send them to another base URL, for example an internal service over HTTP, by setting `MAILCOACH_API_BASE_URL`.

Set it to an absolute HTTP or HTTPS URL, such as `http://mailcoach-service:8080` or `https://internal.example.com/mailcoach`. A port and path prefix are optional. Do not include `/api/transactional-mails/send`, a query string, or a fragment. The transport appends the endpoint itself and removes trailing slashes.

The override takes precedence over `Domain`, but `Domain` and `Token` remain required. Omitting the override, or setting it to an empty string, keeps the default HTTPS URL based on `Domain`.

Only use HTTP on a trusted network because the token and mail content are sent without TLS encryption.

## Customization

To change the mailer settings, pass a callback to `New`. It runs after environment defaults:

```go
func Mailcoach() laravel.Package {
    return mailcoachmailer.New(func(cfg *mailcoachmailer.Config) {
        cfg.Timeout = 30 * time.Second
    })
}
```

The default timeout is ten seconds. Set `cfg.Transport` to a native `mail.Transport` if you want to replace delivery entirely.
