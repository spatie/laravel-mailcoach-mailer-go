# Changelog

All notable changes will be documented here.

## v0.1.1

- Reject redirects instead of forwarding private mail content to another endpoint.
- Disable inherited HTTP retries while preserving Laravel's queued-mail rejection classification.

## v0.1.0

- Port the PHP Mailcoach mailer to Laravel Go v0.1.0.
- Send regular mail and saved templates with replacements, sending-mailer selection and fake sends.
- Preserve recipients, attachments and inline content IDs through the transactional API.
- Support native notifications and queued mail, customizable transports and a test-mail command.
- Document configuration, PHP differences and failure handling.
