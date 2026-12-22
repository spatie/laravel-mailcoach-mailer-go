package mailcoachmailer_test

import (
	"context"
	"encoding/base64"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	mailer "github.com/spatie/laravel-mailcoach-mailer-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclient"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/notification"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func newApp(t testing.TB, pkg laravel.Package, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	with = append([]laraveltest.Option{laraveltest.Env(map[string]string{
		"MAIL_MAILER": "mailcoach", "MAILCOACH_DOMAIN": "demo.mailcoach.app",
		"MAILCOACH_API_TOKEN": "test-token", "MAIL_FROM_ADDRESS": "from@example.com",
		"MAIL_FROM_NAME": "Sender",
	})}, with...)
	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{pkg},
		Routes: laravel.Routes{Bare: func(r *routing.Router, _ *config.Config) {
			r.Get("/send", func(r *web.Request) *web.Response {
				if err := mail.To(mail.Addr("to@example.com")).Send(r, welcome{}); err != nil {
					return web.Fail(err)
				}
				return web.Text("sent")
			})
		}},
	}, with...)
}

type welcome struct{}

func (welcome) Build(_ context.Context) mail.Message {
	return mail.Message{Options: []mail.TransportOption{mailer.Options{
		MailName: "welcome", Mailer: "transactional", Fake: true,
		Replacements: map[string]any{"name": "Freek", "order": map[string]any{"id": 42, "items": []string{"Go", "PHP"}}, "nullable": nil},
	}}}
}

func payload(t testing.TB, req *httpclienttest.Request) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(req.Body, &body); err != nil {
		t.Fatal(err)
	}
	return body
}

func TestRenderedMailPreservesRecipientsBodiesAndAttachments(t *testing.T) {
	client := newApp(t, mailer.New(), laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Views = fstest.MapFS{
			"mails/order.html": {Data: []byte("<p>{{.}}</p>")},
			"mails/order.txt":  {Data: []byte("{{.}}")},
		}
	}))
	fake := httpclienttest.New(client).PreventStrayRequests().Respond("demo.mailcoach.app/*", httpclienttest.Status(204))
	message := mail.Message{
		To: []mail.Address{mail.Addr("first@example.com", "First"), mail.Addr("second@example.com")},
		CC: []mail.Address{mail.Addr("copy@example.com")}, BCC: []mail.Address{mail.Addr("hidden@example.com")},
		ReplyTo: []mail.Address{mail.Addr("reply@example.com", "Editor")},
		Subject: "Order #42", View: "mails.order", TextView: "mails.order", Data: "Your order shipped",
		Attachments: []mail.Attachment{mail.AttachData([]byte("Invoice #42"), "invoice.txt").WithMime("text/plain")},
		Inline:      map[string]mail.Attachment{"logo": mail.AttachData([]byte{0, 1, 255}, "brand.png").WithMime("image/png")},
	}
	if err := mail.Send(client.Context(), message); err != nil {
		t.Fatal(err)
	}
	fake.AssertSentCount(1)
	req := fake.Sent()[0]
	if req.Method != "POST" || req.Header.Get("Authorization") != "Bearer test-token" || req.Header.Get("Accept") != "application/json" {
		t.Fatalf("unexpected request: %s %v", req.Method, req.Header)
	}
	body := payload(t, req)
	for key, want := range map[string]string{
		"from": `"Sender" <from@example.com>`, "to": `"First" <first@example.com>,second@example.com`,
		"cc": "copy@example.com", "bcc": "hidden@example.com", "reply_to": `"Editor" <reply@example.com>`,
		"subject": "Order #42", "html": "<p>Your order shipped</p>", "text": "Your order shipped",
	} {
		if body[key] != want {
			t.Errorf("%s = %v, want %s", key, body[key], want)
		}
	}
	files := body["attachments"].([]any)
	if len(files) != 2 {
		t.Fatalf("attachments = %v", files)
	}
	for i, want := range []struct{ name, mime, content, id string }{
		{"invoice.txt", "text/plain", "Invoice #42", ""}, {"brand.png", "image/png", string([]byte{0, 1, 255}), "cid:logo"},
	} {
		file := files[i].(map[string]any)
		data, err := base64.StdEncoding.DecodeString(file["content"].(string))
		if err != nil || string(data) != want.content || file["name"] != want.name || file["content_type"] != want.mime {
			t.Fatalf("attachment %d = %v, decoded %q: %v", i, file, data, err)
		}
		if want.id != "" && file["content_id"] != want.id {
			t.Errorf("content_id = %v, want %s", file["content_id"], want.id)
		}
	}
}

func TestTemplateOptionsSurviveQueueSerializationAndNotifications(t *testing.T) {
	client := newApp(t, mailer.New())
	fake := httpclienttest.New(client).PreventStrayRequests().Respond("demo.mailcoach.app/*", httpclienttest.Status(200))
	client.Get("/send").AssertOK().AssertSee("sent")
	if err := mail.To(mail.Addr("queued@example.com")).Queue(client.Context(), welcome{}); err != nil {
		t.Fatal(err)
	}
	if err := notification.Send(client.Context(), welcomeNotification{}, notification.Routes{"mail": mail.Addr("notification@example.com")}); err != nil {
		t.Fatal(err)
	}
	fake.AssertSentCount(3)
	for i, req := range fake.Sent() {
		body := payload(t, req)
		if body["mail_name"] != "welcome" || body["mailer"] != "transactional" || body["fake"] != "1" || body["subject"] != "" || body["html"] != "" {
			t.Errorf("message %d = %v", i, body)
		}
		replacements := body["replacements"].(map[string]any)
		if replacements["name"] != "Freek" || replacements["nullable"] != nil || replacements["order"].(map[string]any)["id"] != float64(42) {
			t.Errorf("replacements = %v", replacements)
		}
	}
	if payload(t, fake.Sent()[1])["to"] != "queued@example.com" || payload(t, fake.Sent()[2])["to"] != "notification@example.com" {
		t.Fatal("queue or notification recipient lost")
	}
}

type welcomeNotification struct{}

func (welcomeNotification) Messages(_ context.Context, _ notification.Routes) (notification.Messages, error) {
	return notification.Messages{Mail: welcome{}}, nil
}

func TestEndpointDefaultsOverridesAndAppIsolation(t *testing.T) {
	pkg := mailer.New()
	for _, base := range []string{"", "http://mailcoach-service:8080/", "https://internal.example.com:8443/mailcoach///"} {
		t.Run(base, func(t *testing.T) {
			client := newApp(t, pkg, laraveltest.Env(map[string]string{"MAILCOACH_API_BASE_URL": base}))
			fake := httpclienttest.New(client).PreventStrayRequests().Respond("*", httpclienttest.Status(204))
			client.Get("/send").AssertOK()
			want := strings.TrimRight(base, "/")
			if want == "" {
				want = "https://demo.mailcoach.app"
			}
			if fake.Sent()[0].URL != want+"/api/transactional-mails/send" {
				t.Fatalf("URL = %s", fake.Sent()[0].URL)
			}
		})
	}
	client := newApp(t, mailer.New(func(cfg *mailer.Config) { cfg.Domain = "code.example.com"; cfg.Token = "code-token" }))
	fake := httpclienttest.New(client).PreventStrayRequests().Respond("code.example.com/*", httpclienttest.Status(204))
	client.Get("/send").AssertOK()
	if fake.Sent()[0].Header.Get("Authorization") != "Bearer code-token" {
		t.Fatal("code did not override environment")
	}
}

func TestInvalidSettingsStopStartup(t *testing.T) {
	for _, change := range []func(*mailer.Config){
		func(c *mailer.Config) { c.Domain = "" }, func(c *mailer.Config) { c.Token = "" },
		func(c *mailer.Config) { c.Token = "secret\r\nInjected: yes" }, func(c *mailer.Config) { c.Timeout = 0 },
		func(c *mailer.Config) { c.Name = "" }, func(c *mailer.Config) { c.Domain = "https://example.com" },
		func(c *mailer.Config) { c.APIBaseURL = "ftp://example.com" },
		func(c *mailer.Config) { c.APIBaseURL = "https://user:pass@example.com" },
		func(c *mailer.Config) { c.APIBaseURL = "https://example.com?" },
		func(c *mailer.Config) { c.APIBaseURL = "https://example.com#" },
		func(c *mailer.Config) { c.APIBaseURL = "/relative" },
	} {
		_, err := laravel.New(laravel.Options{Config: laraveltest.Config(), Env: config.NewEnv(nil), Packages: []laravel.Package{
			mailer.New(func(c *mailer.Config) { c.Domain = "example.com"; c.Token = "test-token" }, change),
		}})
		if err == nil || !strings.Contains(err.Error(), "mailcoach:") {
			t.Fatalf("invalid settings accepted: %v", err)
		}
	}
}

func TestAcceptanceAndRejectionClassification(t *testing.T) {
	for _, status := range []int{200, 204, 201, 202, 301, 403, 408, 409, 422, 429, 500} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			client := newApp(t, mailer.New(), laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
				options.HTTP = func(c *httpclient.Client) *httpclient.Client { return c.Retry(3) }
			}))
			fake := httpclienttest.New(client).PreventStrayRequests().Respond("*", httpclienttest.Text("provider detail").WithStatus(status))
			err := mail.To(mail.Addr("to@example.com")).Send(client.Context(), welcome{})
			fake.AssertSentCount(1)
			if status == 200 || status == 204 {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			var rejected *mail.RejectedError
			if !errors.As(err, &rejected) || rejected.Status != status || !strings.Contains(err.Error(), "provider detail") {
				t.Fatalf("rejection = %v", err)
			}
			wantPermanent := status == 403 || status == 422
			if rejected.Permanent() != wantPermanent {
				t.Fatalf("permanent = %v", rejected.Permanent())
			}
		})
	}
}

type replacement struct{ emails []*mail.Email }

func (r *replacement) Send(_ context.Context, email *mail.Email) error {
	r.emails = append(r.emails, email)
	return nil
}

func TestReplacementTransportAndTestCommand(t *testing.T) {
	replaced := &replacement{}
	client := newApp(t, mailer.New(func(c *mailer.Config) {
		c.Name = "custom"
		c.Transport = replaced
	}), laraveltest.Env(map[string]string{"MAIL_MAILER": "custom"}))
	client.Command("mailcoach-mailer:send-test --mailer=custom --from=other@example.com", laraveltest.Answer("To which email address should we send a test?", "recipient@example.com")).AssertSuccessful().AssertErrorOutputContains("please check if it arrived")
	if len(replaced.emails) != 1 || replaced.emails[0].From.Email != "other@example.com" || !replaced.emails[0].HasTo("recipient@example.com") {
		t.Fatalf("replacement not used: %v", replaced.emails)
	}
	client.Command("mailcoach-mailer:send-test --mailer=log --to=recipient@example.com").AssertFailed()
	client.Command("mailcoach-mailer:send-test --mailer=custom --to=not-an-email").AssertFailed()
	if len(replaced.emails) != 1 {
		t.Fatal("invalid command sent an email")
	}
	client.Get("/send").AssertOK()
	if err := mail.To(mail.Addr("queued@example.com")).Queue(client.Context(), welcome{}); err != nil {
		t.Fatal(err)
	}
	if len(replaced.emails) != 3 || !replaced.emails[2].HasTo("queued@example.com") {
		t.Fatal("normal and queued mail did not use the replacement")
	}
	ordinary := newApp(t, mailer.New())
	fake := httpclienttest.New(ordinary).PreventStrayRequests().Respond("*", httpclienttest.Status(422))
	ordinary.Command("mailcoach-mailer:send-test --to=recipient@example.com").AssertFailed().AssertErrorOutputMissing("please check if it arrived")
	fake.AssertSentCount(1)
}

func TestRealHTTPAndCancellation(t *testing.T) {
	download := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "downloaded attachment")
	}))
	defer download.Close()
	originalClient := http.DefaultClient
	http.DefaultClient = download.Client()
	defer func() { http.DefaultClient = originalClient }()
	requests := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		requests <- r.URL.Path + ":" + r.Header.Get("Authorization") + ":" + string(data)
		w.WriteHeader(204)
	}))
	defer server.Close()
	client := newApp(t, mailer.New(func(c *mailer.Config) { c.APIBaseURL = server.URL + "/prefix/" }))
	message := welcome{}.Build(client.Context())
	message.Attachments = []mail.Attachment{mail.AttachURL(download.URL + "/attachment").As("download.txt").WithMime("text/plain")}
	if err := mail.To(mail.Addr("real@example.com")).Send(client.Context(), message); err != nil {
		t.Fatal(err)
	}
	if got := <-requests; !strings.HasPrefix(got, "/prefix/api/transactional-mails/send:Bearer test-token:") || !strings.Contains(got, "ZG93bmxvYWRlZCBhdHRhY2htZW50") {
		t.Fatal(got)
	}
	ctx, cancel := context.WithCancel(client.Context())
	cancel()
	if err := mail.To(mail.Addr("real@example.com")).Send(ctx, welcome{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation = %v", err)
	}
}

func TestRequestTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		<-r.Context().Done()
	}))
	defer server.Close()
	client := newApp(t, mailer.New(func(c *mailer.Config) {
		c.APIBaseURL = server.URL
		c.Timeout = 20 * time.Millisecond
	}))
	err := mail.To(mail.Addr("to@example.com")).Send(client.Context(), welcome{})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("timeout = %v", err)
	}
}

func TestRedirectDoesNotForwardMail(t *testing.T) {
	var forwarded atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirected" {
			forwarded.Store(true)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		http.Redirect(w, r, "/redirected", http.StatusTemporaryRedirect)
	}))
	defer server.Close()
	client := newApp(t, mailer.New(func(c *mailer.Config) { c.APIBaseURL = server.URL }))
	err := mail.To(mail.Addr("to@example.com")).Send(client.Context(), welcome{})
	var rejected *mail.RejectedError
	if !errors.As(err, &rejected) || rejected.Status != http.StatusTemporaryRedirect {
		t.Fatalf("redirect = %v", err)
	}
	if forwarded.Load() {
		t.Fatal("redirect received private mail content")
	}
}

func TestAttachmentFailuresAndUnsupportedMetadataDoNotSubmit(t *testing.T) {
	client := newApp(t, mailer.New())
	fake := httpclienttest.New(client).PreventStrayRequests()
	directory := t.TempDir()
	large := filepath.Join(directory, "large.bin")
	f, err := os.Create(large)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(13 << 20); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	for _, message := range []mail.Message{
		{Headers: map[string]string{"X-Custom": "value"}},
		{Tags: map[string]string{"type": "welcome"}},
		{Attachments: []mail.Attachment{mail.AttachFile(filepath.Join(directory, "missing"))}},
		{Attachments: []mail.Attachment{mail.AttachFile(large), mail.AttachFile(large)}},
		{Options: []mail.TransportOption{mailer.Options{Replacements: map[string]any{"invalid": make(chan int)}}}},
	} {
		if err := mail.To(mail.Addr("to@example.com")).Send(client.Context(), message); err == nil {
			t.Fatalf("invalid message accepted: %v", message)
		}
	}
	fake.AssertNothingSent()
}

func ExampleOptions() {
	message := mail.Message{Options: []mail.TransportOption{mailer.Options{
		MailName: "order-shipped", Replacements: map[string]any{"order_number": 42},
	}}}
	fmt.Println(message.Options[0].TransportOption())
	// Output: mailcoach.options
}

func ExampleNewTransport() {
	_, err := mailer.NewTransport(mailer.Config{Domain: "example.mailcoach.app", Token: "example-token", Timeout: 10 * time.Second})
	fmt.Println(err)
	// Output: <nil>
}
