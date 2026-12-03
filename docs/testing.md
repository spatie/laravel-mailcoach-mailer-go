---
title: Testing
weight: 90
---

Run `go test -race ./...` to execute the tests and examples. Run `go vet ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Format code with `gofmt -w .`.

Tests use isolated `laraveltest.New` applications, host routes, the framework HTTP fake with stray requests prevented, and a real local HTTP server. They cover regular mail, templates, nested replacements, notifications, native synchronous queue delivery, recipient separation, attachments, errors, cancellation, environment overrides, transport replacement and the test command. No Mailcoach account is needed.

The regular-mail test renders registered HTML and text views before checking the API payload. Redirect tests use a real HTTP server, and rejection tests enable global HTTP retries to verify that one transport send still makes only one request.

The queue test exercises Laravel's encrypted serialized mail job on its synchronous connection. It does not establish Redis or database worker durability, retry scheduling or production inbox delivery. Use `mailtest.New(client)` to record your application's mail without reaching the transport. `Options.Fake` is a server-side fake and is not a substitute for a local test fake.

The port was checked against PHP `laravel-mailcoach-mailer` at `1085803a15b57fc24c243e84cab00747d93bc142`, its `mailcoach-mailer` transport at `261e28220381beef9de3ad7e03ceb02ef51c675b`, and Rust `laravel-mailcoach-mailer-rust` at `372422eac55d722d9884f45afc148ccfec79e6b3`. PHP defines the behavior. Rust supplied reference cases for inline attachments, structured replacements, status handling and queue serialization.
