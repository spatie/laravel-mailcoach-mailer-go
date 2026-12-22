---
title: Introduction
weight: 1
---

[Mailcoach](https://mailcoach.app) is an affordable platform for all things mail. It can send campaigns to lists of any size. It also provides flexible email automation to set up drip campaigns and more.

You can also use Mailcoach to send transactional mails. This package contains a driver so you can send any Laravel Go mailable through Mailcoach.

```go
func sendOrder(ctx context.Context) error {
    return mail.To(mail.Addr("john@example.com")).Send(ctx, OrderShipped{})
}
```

On Mailcoach, you can see an archive of sent mails. If you activated the feature, you can also see the opens and clicks of all transactional mails. It's possible to resend any transactional mail straight from the Mailcoach UI.

You can create email templates on Mailcoach and use those templates in your app. Marketeers can write mails without a developer needing to make code changes.

This is how you would use a Mailcoach template in a mailable:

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

Start with [installation and setup](installation-and-setup.md), then read [usage](usage.md) for notifications and other mail options.
