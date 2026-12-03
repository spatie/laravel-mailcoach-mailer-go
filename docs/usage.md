---
title: Usage
weight: 3
---

## Send regular mail

Use a native `mail.Message` or implement `Build() mail.Message` on your own mailable. Sender defaults come from `MAIL_FROM_ADDRESS` and `MAIL_FROM_NAME`. Laravel renders views and validates addresses before sending.

```go
func sendOrder(ctx context.Context, invoicePDF []byte) error {
    return mail.To(mail.Addr("john@example.com")).Send(ctx, mail.Message{
        Subject: "Your order shipped",
        HTML: "<p>Your order is on its way.</p>",
        Text: "Your order is on its way.",
        ReplyTo: []mail.Address{mail.Addr("support@example.com", "Support")},
        Attachments: []mail.Attachment{
            mail.AttachData(invoicePDF, "invoice.pdf").WithMime("application/pdf"),
        },
    })
}
```

In a handler, pass `r`, the `*web.Request`, as the context. In a job, listener or command, pass its `ctx`. Use `mail.Use("mailcoach")` to select the named Laravel mailer explicitly. Display names are preserved. Cc and Bcc remain in their own fields and are not copied into To.

For application templates, set `View: "mails.order-shipped"`, `Data: order` and optionally `TextView: "mails.order-shipped"` on the message. Laravel renders the registered `.html` and `.txt` views before this transport receives the email. Without `Text` or `TextView`, Laravel generates the text alternative. Mail views run without an HTTP request, so use `route`, `url` and `config` rather than request-only helpers such as `session` or `csrfField`.

## Use a Mailcoach template

Create a transactional mail in Mailcoach, then name it in the mailable's options:

```go
func (OrderShipped) Build() mail.Message {
    return mail.Message{
        Options: []mail.TransportOption{mailcoachmailer.Options{
            MailName: "order-shipped",
            Replacements: map[string]any{
                "first_name": "Freek",
                "order": map[string]any{"number": 42},
            },
            Mailer: "transactional",
        }},
    }
}
```

Attach one `Options` value per message. `MailName` replaces PHP's `mailcoachMail` or `usingMail` call. `Replacements` replaces `replacing` and accepts JSON-serializable values, including arrays and objects. Map keys are literal placeholder names, not nested paths. Go preserves a `nil` value as JSON null, unlike PHP's replacement header, which turns null into an empty string.

`Mailer` chooses Mailcoach's sending mailer, not Laravel's named mailer. Leave it empty to use Mailcoach's default. Set `Fake: true` to ask Mailcoach to record a fake send. This still contacts Mailcoach. False omits the fake flag and uses normal delivery.

The saved mail supplies the content and subject when those fields are empty. Go needs no placeholder body or subject. Set an explicit subject or body if you want to override it. You may also use options without a saved template name.

The endpoint has no fields for arbitrary headers or tags. This port rejects nonempty `Headers` and `Tags` rather than silently discarding them. Use typed options instead of PHP's special `X-Mailcoach-*` header classes.

## Notifications

Return a native mailable or `mail.Message` from your notification's `Messages` method. Attach the same options. There is no separate `MailcoachMessage` type, and Laravel Go does not infer a subject from the notification's class name.

```go
func (Welcome) Messages(user *User) (notification.Messages, error) {
    return notification.Messages{
        Mail: mail.Message{Options: []mail.TransportOption{
            mailcoachmailer.Options{MailName: "welcome"},
        }},
    }, nil
}
```

Your recipient's `MailAddress() mail.Address` method supplies the address. Send with `notification.Send(ctx, Welcome{}, user)` or queue it using Laravel's notification API.

## Attachments

Use Laravel's native attachment constructors for memory, files, storage, embedded files or URLs. The transport reads attachments before submitting the mail, preserves names and MIME types, and base64-encodes the content. The combined byte limit is 25 MiB. Read failures stop delivery.

For inline images, use `mail.Message.Inline` with a content ID as the key and `cid:your-key` in the HTML. The API receives `content_id: "cid:your-key"`. URL attachments must use HTTPS, even when your Mailcoach API base URL uses internal HTTP. Laravel's attachment reader downloads them with the request context. That reader uses Go's standard HTTP client, not the framework HTTP fake. Use a trusted local TLS test server for URL attachment tests.

## Queuing and failures

```go
func queueOrder(ctx context.Context) error {
    return mail.To(mail.Addr("john@example.com")).
        OnConnection("redis").OnQueue("transactional").
        Queue(ctx, OrderShipped{})
}
```

Laravel owns queue placement, encrypted serialization, retries and worker execution. Mailcoach options survive JSON serialization. Register this package in worker applications too. Application-defined mailables and jobs remain your own types. No package job needs replacing.

Only HTTP 200 and 204 mean Mailcoach accepted the request. Other statuses return `*mail.RejectedError`, inspectable with `errors.As`. Its `Status` retains 403 for authorization failures and 422 for invalid mail, while `Permanent()` follows Laravel's queue policy. Other 4xx responses are permanent except 408, 409 and 429. Server and connection errors remain retryable. Error bodies may contain personal data.

The transport makes one HTTP attempt per send, even when the application enables global HTTP retries. It does not follow redirects, so a redirect cannot forward mail content or credentials to another endpoint. Redirects return a rejection with the original status.

The transport does not promise idempotency. A timeout may occur after acceptance, so retrying can send twice. Acceptance does not prove inbox delivery.

## Send a test email

```sh
laravel mailcoach-mailer:send-test --to=john@example.com
```

The command accepts `--from`, `--to` and `--mailer`. The sender and mailer default to the application's mail settings. If `--to` is absent, it prompts with the application's default sender address. The selected mailer must match the name registered by the package.

The command sends a short HTML and text email through the regular mail API. Invalid addresses, a different mailer or a delivery failure return a failing exit status. It confirms acceptance only after sending succeeds.
