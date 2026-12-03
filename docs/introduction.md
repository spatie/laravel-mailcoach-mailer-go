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

Start with [installation and setup](installation-and-setup.md), then read [usage](usage.md).

This is a port of [spatie/laravel-mailcoach-mailer](https://github.com/spatie/laravel-mailcoach-mailer). The PHP repository documents usage in its README and links to Mailcoach's transactional-mail guide rather than shipping Markdown docs. These pages follow those sections and the Rust port's flat documentation layout.
