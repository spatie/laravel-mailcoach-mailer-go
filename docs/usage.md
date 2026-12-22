---
title: Usage
weight: 3
---

## Send regular mail

You can send any Laravel Go mailable through Mailcoach:

```go
func sendOrder(ctx context.Context) error {
    return mail.To(mail.Addr("john@example.com")).Send(ctx, mail.Message{
        Subject: "Your order shipped",
        HTML: "<p>Your order is on its way.</p>",
    })
}
```

In a handler, pass the request as the context. In a job or listener, pass its `ctx`. You can use Laravel's regular mail options for text, views, recipients and attachments.

## Use a Mailcoach template

You can create email templates on Mailcoach and use those templates in your app. This is how you would send a mail using a Mailcoach template:

```go
type OrderShipped struct{}

func (OrderShipped) Build(ctx context.Context) mail.Message {
    return mail.Message{
        Options: []mail.TransportOption{mailcoachmailer.Options{
            MailName: "name-of-your-mailcoach-template",
            Replacements: map[string]any{"placeholderName": "placeHolderValue"},
        }},
    }
}
```

Import `"context"` for the mailable's `Build` method.

The saved mail supplies the content and subject when those fields are empty. Use `Mailer` in the options to choose Mailcoach's sending mailer. This is separate from Laravel's named mailer. Set `Fake: true` to record a fake send in Mailcoach. A fake send still makes an HTTP request.

Use `Options` rather than PHP's `X-Mailcoach-*` headers. The Go transport does not support arbitrary headers or tags.

## Notifications

If you want to send a mail notification using a Mailcoach template, return a `mail.Message` with the same options from your notification:

```go
type Welcome struct{}
type User struct{ Email string }

func (u *User) MailAddress() mail.Address {
    return mail.Addr(u.Email)
}

func (Welcome) Messages(ctx context.Context, user *User) (notification.Messages, error) {
    return notification.Messages{
        Mail: mail.Message{Options: []mail.TransportOption{
            mailcoachmailer.Options{
                MailName: "name-of-your-mailcoach-template",
                Replacements: map[string]any{"placeholderName": "placeHolderValue"},
            },
        }},
    }, nil
}
```

Send it with `notification.Send(ctx, Welcome{}, user)`. There is no separate `MailcoachMessage` type in Go.

## Send a test email

You can check your configuration by sending a test email:

```sh
laravel mailcoach-mailer:send-test --to=john@example.com
```

Use `--from` to choose a sender or `--mailer` to select the name registered by the package. Without `--to`, the command asks for a recipient.

You'll find more about transactional mails in the [Mailcoach documentation](https://mailcoach.app/resources/learn-mailcoach/features/transactional).
