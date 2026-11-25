# postilon-go

Go client for the [Postilon](https://postilon.com) transactional email API. Standard library only, Go 1.22 or later.

Full API documentation: [postilon.com/docs](https://postilon.com/docs). Package reference: [pkg.go.dev/github.com/postilon/postilon-go](https://pkg.go.dev/github.com/postilon/postilon-go).

## Install

```bash
go get github.com/postilon/postilon-go
```

## Send an email

Create an API key in the dashboard under **API Keys**, and keep it in an environment variable.

```go
import "github.com/postilon/postilon-go"

client := postilon.NewClient(os.Getenv("POSTILON_API_KEY"))

email, err := client.Emails.Send(ctx, &postilon.SendEmailParams{
	From:    "Acme <hello@acme.com>",
	To:      []string{"jane@example.com"},
	Subject: "Your sign-in code",
	HTML:    "<p>Your code is <strong>482913</strong>.</p>",
	Text:    "Your code is 482913.",
})
// email.ID: "msg_…", email.Status: "queued"
```

`SendEmailParams` has every field of [`POST /v1/emails`](https://postilon.com/docs/sending): `Cc`, `Bcc`, `ReplyTo`, `Headers`, `Tags`, `Attachments`, `TemplateID` with `Variables`, `ScheduledAt` and `Stream`. An attachment's `Content` is the file's bytes (the SDK sends it in Base64), or set `FileID` to a file from `client.Files.Upload`; `ContentID` shows an image inline as `cid:` in the HTML.

Every method takes a `context.Context` first and returns the decoded response. `NewClient` takes options: `postilon.WithBaseURL("http://localhost:8080")` changes the API address, and `postilon.WithHTTPClient(h)` sends requests with your own `*http.Client` instead of one with a 30-second timeout. A client is safe for concurrent use.

## Resources

| Field | Methods |
| --- | --- |
| `client.Emails` | `Send`, `SendBatch` (up to 100, all or nothing), `Get`, `List`, `Cancel` (a queued or scheduled email) |
| `client.Domains` | `Create`, `List`, `Get`, `Verify` (check DNS now), `Update` (tracking, inbound), `Delete` |
| `client.Templates` | `Create`, `List`, `Get`, `Update`, `Delete` |
| `client.Files` | `Upload`, `List`, `Delete` |
| `client.Suppressions` | `List`, `Create` (in every stream, or one), `Delete` |
| `client.Streams` | `List`, `Create`, `Get`, `Update` (the description), `Delete` |
| `client.Webhooks` | `Create`, `List`, `Get`, `Update`, `Delete`, `Test`, `ListEventTypes`, `ListDeliveries`, `ReplayDelivery`, `VerifySignature` |
| `client.Inbound` | `List`, `Get`, `Attachment`, `Raw` |

Optional fields of an update are pointers, so that `false` and `""` can be sent: use `postilon.Bool` and `postilon.String`.

```go
domain, err := client.Domains.Update(ctx, "dom_…", &postilon.UpdateDomainParams{
	OpenTrackingEnabled: postilon.Bool(false),
})
```

## Streams

Streams separate kinds of email in a workspace, such as receipts and newsletters, each with its own stats and suppressions. Every workspace has the `transactional` stream (`postilon.DefaultStream`), which cannot be changed or deleted. Create others with a name of 1 to 32 lowercase letters, digits or hyphens:

```go
_, err := client.Streams.Create(ctx, &postilon.CreateStreamParams{Name: "receipts", Description: "Order receipts"})
```

Send in a stream with `Stream` on `SendEmailParams` (or on `SendBatchParams`, for the whole batch). Without it, an email goes in the API key's stream, or else in `transactional`; a key bound to a stream cannot send in another (`403 stream_restricted`). Emails carry their `Stream`, `ListEmailsParams.Stream` filters by it, and email webhook events include it. A suppression with a `Stream` applies only there; without one it applies to every stream. Creating a stream with a name in use fails with `409 stream_exists`, and a stream that an active API key sends in cannot be deleted (`409 stream_in_use`).

## Test keys

`ps_test_…` keys are for development: emails are accepted, rendered and reported like real ones, but nothing is delivered and no credits are used, and any `From` address works. `ps_live_…` keys send real mail from a [verified domain](https://postilon.com/docs/domains). The SDK treats both the same.

## Idempotency

Set an idempotency key, such as the order or event ID the email is for, so a retried request never sends twice. It is sent as the `Idempotency-Key` header:

```go
_, err := client.Emails.Send(ctx, &postilon.SendEmailParams{
	From:           "billing@acme.com",
	To:             []string{"jane@example.com"},
	Subject:        "Receipt for order #123",
	Text:           "Thanks.",
	IdempotencyKey: "receipt-order-123",
})
```

A retry with the same key and body returns the original response. The same key with a different body fails with `409 idempotency_key_reused`, so use one key per email.

## Errors

When the API answers with an error, the method returns a `*postilon.Error` with the HTTP `Status`, the `Code` and the `Message` ([list of codes](https://postilon.com/docs/errors)). Network failures and cancelled contexts return the error the `http.Client` returned.

```go
_, err := client.Emails.Send(ctx, params)
var perr *postilon.Error
switch {
case errors.As(err, &perr) && perr.Code == "rate_limit_exceeded":
	// perr.RateLimitReset: when the window resets, in Unix seconds (X-RateLimit-Reset)
case errors.As(err, &perr):
	log.Println(perr.Status, perr.Code, perr.Message) // 403 domain_not_verified …
case err != nil:
	return err
}
```

A workspace can make 100 requests per second; use `Emails.SendBatch` for many emails at once. `429 daily_limit_reached` means the daily sending limit is reached, and retrying within the second will not help. The stream codes are `403 stream_restricted`, `409 stream_exists` and `409 stream_in_use`. An error response that is not JSON (from a proxy, say) gets the code `http_error`. A client made without an API key returns `postilon.ErrMissingAPIKey` from every call.

## Pagination

Lists return a `*postilon.List[T]` with `Data`, `Count`, `Total` and `HasMore`, and take `Limit` (default 100, at most 1000) and `Offset`, newest first. The params may be `nil`.

```go
params := &postilon.ListEmailsParams{Status: "bounced", Limit: 100}
for {
	page, err := client.Emails.List(ctx, params)
	if err != nil {
		return err
	}
	for _, email := range page.Data {
		fmt.Println(email.ID, email.To)
	}
	if !page.HasMore {
		break
	}
	params.Offset += page.Count
}
```

## Verify webhooks

Each webhook request carries `X-Postilon-Signature: t=<unix>,v1=<hex>`. Verify it against the **raw** body, before any JSON parsing, with the endpoint's signing secret (`whsec_…`, returned when the endpoint is created). Signatures older than 5 minutes are refused; change that with `postilon.WithTolerance(d)`.

```go
http.HandleFunc("/webhooks/postilon", func(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil || !postilon.VerifyWebhookSignature(body, r.Header.Get("X-Postilon-Signature"), os.Getenv("POSTILON_WEBHOOK_SECRET")) {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	var event postilon.WebhookEvent
	if err := json.Unmarshal(body, &event); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if event.Type == "email.bounced" {
		var data postilon.EmailEventData
		json.Unmarshal(event.Data, &data)
		// data.Recipient bounced
	}
	w.WriteHeader(http.StatusOK)
})
```

`event.Data` is the event's JSON data: decode it into `EmailEventData` for the `email.*` delivery events, `InboundEventData` for `email.received` and `TestEventData` for `webhook.test`. `client.Webhooks.VerifySignature(...)` is the same function. Answer with a `2xx` within 8 seconds and do slow work afterwards. Events can arrive more than once and out of order, so use the event `ID` to ignore duplicates. See [Webhooks](https://postilon.com/docs/webhooks).

## Receive email

Turn on inbound for a verified domain (or a subdomain of it), and add the MX record it returns:

```go
domain, err := client.Domains.Update(ctx, "dom_…", &postilon.UpdateDomainParams{
	InboundDomain: postilon.String("reply.acme.com"),
})
// domain.InboundRecord: MX reply.acme.com inbound.postilon.com, priority 10
```

Each message then reaches your webhooks as `email.received`, with its text and HTML (up to 256 KB), attachment list, SPF, DKIM and DMARC results and a `Spam` flag. Read received email with `client.Inbound.List`, `Get`, `Attachment(ctx, id, index)` and `Raw(ctx, id)`; the last two return `[]byte` (`net/mail.ReadMessage` parses the raw message). `InboundDomain: postilon.String("")` turns inbound off. See [Inbound email](https://postilon.com/docs/inbound).

## License

MIT, see [LICENSE](./LICENSE).
