# postilon-go

Go client for the [Postilon](https://postilon.com) email API: transactional email, inboxes, and marketing email to your Audience. Standard library only, Go 1.22 or later.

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

`SendEmailParams` has every field of [`POST /v1/emails`](https://postilon.com/docs/sending): `Cc`, `Bcc`, `ReplyTo` (one address, or several separated by commas), `Headers`, `Tags`, `Attachments`, `TemplateID` with `Variables` or, as in Resend, `Template: &postilon.TemplateRef{ID, Variables}`, `ScheduledAt` and `Stream`. An attachment's `Content` is the file's bytes (the SDK sends it in Base64), or set `FileID` to a file from `client.Files.Upload`; `ContentID` shows an image inline as `cid:` in the HTML.

Every method takes a `context.Context` first and returns the decoded response. `NewClient` takes options: `postilon.WithBaseURL("http://localhost:8080")` changes the API address, and `postilon.WithHTTPClient(h)` sends requests with your own `*http.Client` instead of one with a 30-second timeout. A client is safe for concurrent use.

## Resources

| Field | Methods |
| --- | --- |
| `client.Emails` | `Send`, `SendBatchEmails` (up to 1,000 whole emails, as Resend's batch send; no attachments), `SendBatch` (up to 1,000 recipients of shared content), both all or nothing unless given `SendBatchOptions{Validation: BatchValidationPermissive}`, which leaves out the emails that fail a check and lists them in `Errors`, `Get`, `List`, `Update` (reschedule a scheduled email), `Cancel` (a queued or scheduled email), `Resend` ([send an email again](https://postilon.com/docs/sending#send-an-email-again)), `Validate` and `ValidateBatch` (whether an address can receive mail; 40 credits each), `Share` (a link that shows the email for 48 hours), `ExportCSV` (every email, as CSV) |
| `client.Domains` | `Create` (with Resend's `CustomReturnPath`), `List`, `Get`, `Verify` (check DNS now), `ConnectLink` and `ZoneFile` (add the records at the DNS provider), `DMARCReport` (who sends in the domain's name), `Update` (tracking, inbound), `Delete`, `GetTracking`, `SetTracking`, `VerifyTracking`, `DeleteTracking` (a custom tracking subdomain) |
| `client.Templates` | `Create`, `List`, `Get`, `Update` (the draft), `Publish`, `Duplicate`, `ListVersions`, `GetVersion`, `RestoreVersion`, `Delete` |
| `client.Files` | `Upload`, `List`, `Delete` |
| `client.Suppressions` | `List`, `Search` (the addresses that contain a text), `Create` (in every stream, or one), `Import` and `ExportCSV` ([a list as CSV](https://postilon.com/docs/suppressions#import-and-export-a-list)), `Delete` |
| `client.Streams` | `List`, `Create`, `Get`, `Update` (the description), `Delete` |
| `client.Webhooks` | `Create`, `List`, `Get`, `Update`, `Delete`, `Test`, `ListEventTypes`, `ListDeliveries`, `ReplayDelivery`, `ReplayFailed` (after an outage), `RotateSecret` ([change the signing secret](https://postilon.com/docs/webhooks#change-the-secret)), `VerifySignature` |
| `client.Inbound` | `List`, `Get`, `Attachment`, `Raw`, `Forward` |
| `client.ForwardingRules` | `Create`, `List`, `Get`, `Update`, `Delete` ([forwarding](https://postilon.com/docs/inbound#forwarding)) |
| `client.Inboxes` | `Create`, `List`, `Get`, `Update`, `Delete`, `SendEmail`, `ListThreads`, `SearchThreads`, `GetThread`, `UpdateThread`, `DeleteThread`, `ListThreadEmails`, `GetThreadEmail`, `Reply`, `Forward`, `CreateDraft`, `ListDrafts`, `GetDraft`, `UpdateDraft`, `DeleteDraft`, `SendDraft`, `AddThreadLabels`, `SetThreadLabels`, `RemoveThreadLabel`, `CreateLabel`, `ListLabels`, `UpdateLabel`, `DeleteLabel` |
| `client.Contacts` | `Create`, `List`, `Get`, `Update`, `Delete` (by ID or email address), `ListSegments`, `AddToSegment`, `RemoveFromSegment`, `ListTopics`, `ListConsents`, `UpdateTopics`, `Import` (a CSV), `ListImports`, `GetImport` |
| `client.ContactProperties` | `Create`, `List`, `Get`, `Update` (the fallback value), `Delete` |
| `client.Segments` | `Create`, `List`, `Get`, `Update`, `Delete`, `ListContacts` |
| `client.Topics` | `Create`, `List`, `Get`, `Update`, `Delete` |
| `client.Forms` | `Create`, `List`, `Get`, `Update`, `Delete`, `ListSubmissions` ([signup forms](https://postilon.com/docs/forms)) |
| `client.Broadcasts` | `Create`, `List`, `Get`, `Update`, `Delete`, `Send` (now or scheduled), `Cancel`, `Duplicate`, `Test`, `ListRecipients`, `ExportRecipientsCSV` (every email of it, as CSV) |
| `client.Automations` | `Create`, `List`, `Get`, `Update`, `Delete`, `Activate`, `Pause`, `TestStep`, `ListRuns`, `GetRun`, `CancelRun`, `RetryRun` |
| `client.Events` | `Send`, `Create`, `List`, `Get`, `Update` (the schema), `Delete` |
| `client.Marketing` | `Usage`, `GetSettings`, `UpdateSettings` (the postal address broadcasts show, and the [limit per contact](https://postilon.com/docs/broadcasts#limit-per-contact)) |
| `client.Analytics` | `Get` (emails per day, rates, sender domains and bounces) |
| `client.APIKeys` | `Create`, `List`, `Pause`, `Resume`, `Revoke`, `Delete` |
| `client.Credits` | `Get` (balance, next expiry, live recipients in the last 24 hours), `ListLedger` (every change of the balance) |
| `client.Workspaces` | `Usage` (domains, members and request rate against the limits), `ListAuditLog` (who changed what; needs a key with `audit_log: read`) |

Optional fields of an update are pointers, so that `false` and `""` can be sent: use `postilon.Bool` and `postilon.String`.

```go
domain, err := client.Domains.Update(ctx, "dom_…", &postilon.UpdateDomainParams{
	OpenTrackingEnabled: postilon.Bool(false),
})
```

## Scheduling and templates

With `ScheduledAt`, at most 30 days ahead, the email waits as `scheduled`. Until it goes out, `Emails.Update` moves it to another time in the future (`400 invalid_scheduled_at` otherwise; `409 cannot_reschedule` once it is no longer scheduled), and `Emails.Cancel` cancels it:

```go
email, err = client.Emails.Update(ctx, email.ID, &postilon.UpdateEmailParams{ScheduledAt: time.Now().Add(48 * time.Hour)})
```

Editing a [template](https://postilon.com/docs/sending#templates) changes its draft; emails are sent with the version last published. `Status` is `draft` until the first `Publish`, then `published`, and `HasUnpublishedVersions` says whether the draft differs from what is sent. A template declares its variables with a `Type` (`string`, `number` or `list`) and an optional `FallbackValue`. Lists for [`{{#each}}`](https://postilon.com/docs/sending#conditions-and-lists), and any other value that is not a string, go in `Values` next to `Variables`:

```go
tmpl, err := client.Templates.Create(ctx, &postilon.CreateTemplateParams{
	Name:            "Order shipped",
	SubjectTemplate: "Order {{ order_id }} is on its way",
	HTMLTemplate:    "<p>Hi {{ name }}, your {{ total }} items have shipped.</p>",
	Variables: []postilon.TemplateVariable{
		{Key: "name", Type: "string", FallbackValue: "there"},
		{Key: "order_id", Type: "string"},
		{Key: "total", Type: "number"},
	},
})
if err != nil {
	return err
}
if _, err := client.Templates.Publish(ctx, tmpl.ID); err != nil {
	return err
}
_, err = client.Emails.Send(ctx, &postilon.SendEmailParams{
	From: "shop@acme.com", To: []string{"jane@example.com"}, TemplateID: tmpl.ID,
	Variables: map[string]string{"order_id": "A-1001", "total": "3"},
})
```

A declared variable without a fallback must be sent (`422 missing_template_variable`), and a `number` variable takes a string that is a number (`422 invalid_template_variable`). Sending with a template never published fails with `422 template_not_published`. `Duplicate` copies the draft into a new draft template named "… (copy)". A template's optional `Alias` (such as `reset-password`; in `UpdateTemplateParams`, `postilon.String("")` removes it) works wherever its ID does: in `TemplateID`, `Template.ID` and every `client.Templates` method. Templates can share a header and footer: create a [layout](https://postilon.com/docs/sending#layouts) with `Type: "layout"` and `{{ @content }}` in its HTML, and give its ID as their `LayoutID`.

## Streams

Streams separate kinds of email in a workspace, such as receipts and newsletters, each with its own stats and suppressions. Every workspace has the `transactional` stream (`postilon.DefaultStream`), which cannot be changed or deleted. Create others with a name of 1 to 32 lowercase letters, digits or hyphens:

```go
_, err := client.Streams.Create(ctx, &postilon.CreateStreamParams{Name: "receipts", Description: "Order receipts"})
```

Send in a stream with `Stream` on `SendEmailParams` (or on `SendBatchParams`, for the whole batch). Without it, an email goes in the API key's stream, or else in `transactional`; a key bound to a stream cannot send in another (`403 stream_restricted`). Emails carry their `Stream`, `ListEmailsParams.Stream` filters by it, and email webhook events include it. A suppression with a `Stream` applies only there; without one it applies to every stream. Creating a stream with a name in use fails with `409 stream_exists`, and a stream that an active API key sends in cannot be deleted (`409 stream_in_use`).

## Test keys

`ps_test_…` keys are for development: emails are accepted, rendered and reported like real ones, but nothing is delivered and nothing counts toward your plan, and any `From` address works. `ps_live_…` keys send real mail from a [verified domain](https://postilon.com/docs/domains). The SDK treats both the same.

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

When the API answers with an error, the method returns a `*postilon.Error` with the HTTP `Status`, the `Code` and the `Message` ([list of codes](https://postilon.com/docs/errors)). Network failures and canceled contexts return the error the `http.Client` returned.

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

Lists return a `*postilon.List[T]` with `Data`, `Count`, `Total` and `HasMore`, and take `Limit` (default 100, at most 1000) and `Offset`, newest first. The params may be `nil`. Threads default to 50 (at most 100). Lists that stay small, such as segments, topics, contact properties, events, imports, inboxes and labels, return everything and take no params.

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

To copy the events of all emails into a warehouse, go on from the last cursor on each run ([guide](https://postilon.com/docs/log-tools#a-warehouse)):

```go
events := &postilon.ListEmailEventsParams{After: loadCursor(), Limit: 1000} // empty the first time
for {
	page, err := client.Emails.ListEvents(ctx, events)
	if err != nil {
		return err
	}
	store(page.Data)
	events.After = page.NextCursor
	saveCursor(events.After)
	if !page.HasMore {
		break
	}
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

`event.Data` is the event's JSON data: decode it into `EmailEventData` for the `email.*` delivery events, `InboundEventData` for `email.received`, `InboxEventData` for the [inbox events](https://postilon.com/docs/webhooks#inbox-events) and `TestEventData` for `webhook.test`. The inbox events are `inbox.created`, `inbox.updated`, `inbox.deleted`, `inbox.thread.created`, `inbox.email.received`, `inbox.email.sent`, `inbox.thread.folder.updated`, `inbox.thread.read.updated`, `inbox.thread.labels.updated`, `inbox.thread.assigned`, `inbox.thread.unassigned` and the drafts' `inbox.draft.created`, `inbox.draft.updated`, `inbox.draft.deleted` and `inbox.draft.sent`; each sets the `InboxEventData` fields it concerns, such as `Thread` and `Email` (the message without its HTML and text) for `inbox.email.received`. `SubscribedEvents: []string{"*"}` gets every type, including those added later. `client.Webhooks.VerifySignature(...)` is the same function. Answer with a `2xx` within 8 seconds and do slow work afterwards. Events can arrive more than once and out of order, so use the event `ID` to ignore duplicates. See [Webhooks](https://postilon.com/docs/webhooks).

## Receive email

Turn on inbound for a verified domain (or a subdomain of it), and add the MX record it returns:

```go
domain, err := client.Domains.Update(ctx, "dom_…", &postilon.UpdateDomainParams{
	InboundDomain: postilon.String("reply.acme.com"),
})
// domain.InboundRecord: MX reply.acme.com inbound-smtp.us-east-1.amazonaws.com, priority 10
```

Each message then reaches your webhooks as `email.received`, with its text and HTML (up to 256 KB), attachment list, SPF, DKIM and DMARC results and a `Spam` flag. Read received email with `client.Inbound.List`, `Get`, `Attachment(ctx, id, index)` and `Raw(ctx, id)`; the last two return `[]byte` (`net/mail.ReadMessage` parses the raw message). `InboundDomain: postilon.String("")` turns inbound off. See [Inbound email](https://postilon.com/docs/inbound).

## Contacts and broadcasts

Your [Audience](https://postilon.com/docs/audience) holds one contact per address, with properties, segments and topics. Get, change or delete a contact by its ID or its address:

```go
contact, err := client.Contacts.Create(ctx, &postilon.CreateContactParams{
	Email:      "jane@example.com",
	FirstName:  "Jane",
	Properties: map[string]any{"plan": "pro"},
	Segments:   []postilon.SegmentRef{{ID: "seg_…"}},
})

_, err = client.Contacts.Update(ctx, "jane@example.com", &postilon.UpdateContactParams{
	Unsubscribed: postilon.Bool(true),
})
```

A segment with `Conditions` is [dynamic](https://postilon.com/docs/audience#dynamic-segments): it holds the contacts that meet them, kept up to date as contacts change. `client.Segments.Preview` counts them first.

```go
segment, err := client.Segments.Create(ctx, &postilon.SegmentParams{
	Name: "Pro customers",
	Conditions: &postilon.SegmentConditions{
		Type: "rule", Field: "contact.properties.plan", Operator: "eq", Value: "pro",
	},
})
```

`client.Contacts.Import` imports a CSV (`Content` is the file's bytes), all or nothing. A [broadcast](https://postilon.com/docs/broadcasts) is saved as a draft; test it, then send it now or schedule it:

```go
b, err := client.Broadcasts.Create(ctx, &postilon.CreateBroadcastParams{
	Name:      "December news",
	From:      "Acme <news@acme.com>",
	Subject:   `What is new, {{ contact.first_name | "friend" }}`,
	SegmentID: "seg_…",
	HTML:      `<p>Hi</p><p><a href="{{ unsubscribe_url }}">Unsubscribe</a></p>`,
})
_, err = client.Broadcasts.Test(ctx, b.ID, &postilon.TestBroadcastParams{To: []string{"you@acme.com"}})

at := time.Date(2026, 12, 24, 9, 0, 0, 0, time.Local)
b, err = client.Broadcasts.Send(ctx, b.ID, &postilon.SendBroadcastParams{ScheduledAt: &at}) // nil sends now
```

A scheduled broadcast that the plan no longer allows when its time comes goes back to draft with `StatusReason` set (`card_required`, `contacts_over_limit` or `marketing_limit_reached`). `client.Marketing.Usage` reports where the workspace stands.

## Template editor in your product

On a Scale plan, let one of your own customers edit a template inside your product. Make a session on your server and show its `URL` in an iframe ([guide](https://postilon.com/docs/embedded-editor)):

```go
session, err := client.Templates.CreateEditorSession(ctx, "tmpl_…", &postilon.CreateEditorSessionParams{
	Origins:  []string{"https://app.acme.com"},
	Customer: "shop_1",
})
```

## Events and automations

An [automation](https://postilon.com/docs/automations) sends marketing email when its trigger fires. Send a custom event when something happens in your app, with an idempotency key built from your own record:

```go
res, err := client.Events.Send(ctx, &postilon.SendEventParams{
	Event:          "user.created",
	Email:          "jane@example.com", // or ContactID
	Payload:        map[string]any{"plan": "pro"},
	IdempotencyKey: "signup-usr_123",
})
// res.RunsStarted: the runs it started
```

Steps take their `Config` as JSON, such as ``json.RawMessage(`{"duration": "3 days"}`)`` for a `delay`. A condition can split the run into [branches](https://postilon.com/docs/automations#branches), and `TestStep` sends one email step, in any branch, as a test:

```go
steps := []postilon.AutomationStep{{
	Key:    "is_pro",
	Type:   "condition",
	Config: json.RawMessage(`{"type": "rule", "field": "event.plan", "operator": "eq", "value": "pro"}`),
	Branches: &postilon.AutomationStepBranches{
		ConditionMet: []postilon.AutomationStep{{Key: "pro_welcome", Type: "send_email", Config: json.RawMessage(`{"from": "Acme <hello@news.acme.com>", "subject": "Welcome to Pro", "html": "<p>…</p>"}`)}},
		ConditionNotMet: []postilon.AutomationStep{
			{Key: "wait", Type: "delay", Config: json.RawMessage(`{"duration": "3 days"}`)},
			{Key: "upgrade", Type: "send_email", Config: json.RawMessage(`{"from": "Acme <hello@news.acme.com>", "subject": "Three things Pro does", "html": "<p>…</p>"}`)},
		},
	},
}}
a, err := client.Automations.Create(ctx, &postilon.CreateAutomationParams{
	Name:    "Welcome series",
	Trigger: &postilon.AutomationTrigger{Type: "event", EventName: "user.created"},
	Steps:   steps,
})
_, err = client.Automations.TestStep(ctx, a.ID, "upgrade", &postilon.TestAutomationStepParams{
	To:      []string{"you@acme.com"},
	Payload: map[string]any{"plan": "free"},
})
```

A run's steps give the `Branch` each condition with branches took.

Two steps [change the contact](https://postilon.com/docs/automations#add-to-segment-and-update-contact) instead of sending email: `add_to_segment` adds it to a segment, and `contact_update` changes it as `Contacts.Update` does (properties are merged, and a nil value removes one). `AddToSegmentStepConfig` and `ContactUpdateStepConfig` marshal into their `Config`:

```go
mark, _ := json.Marshal(postilon.ContactUpdateStepConfig{Properties: map[string]any{"plan": "pro", "trial_ends": nil}})
steps := []postilon.AutomationStep{
	{Key: "join_customers", Type: "add_to_segment", Config: json.RawMessage(`{"segment_id": "seg_…"}`)},
	{Key: "mark_onboarded", Type: "contact_update", Config: mark},
}
```

In a run, such a step has the `SegmentID` it added the contact to, or the `Changes` it made. One that changes nothing completes with the `Reason` `already_in_segment` or `no_change`; one whose segment or property was deleted fails the run (`segment_not_found`, `property_not_found`, `property_type_mismatch`).

A `contact_update` value can be a [variable](https://postilon.com/docs/automations#add-to-segment-and-update-contact) read when the step runs, `AutomationVariable{Var: "event.plan"}` or `contact.<field>`. Three more steps send no email: [`topic_update`](https://postilon.com/docs/automations#update-topic-subscription) opts the contact in to or out of a topic, [`skip_repeats`](https://postilon.com/docs/automations#skip-repeats) ends the run (`skipped`, `skip_repeats`) when the contact already went through it, and [`contact_delete`](https://postilon.com/docs/automations#delete-contact) (`Config` `{}`) deletes the contact and ends the run. A [`wait_for_event`](https://postilon.com/docs/automations#wait-for-an-event) step waits until the contact receives the event, or until `Timeout`; the run keeps the payload in `WaitEvents`, which a condition after it reads as `wait_events.<event_name>`:

```go
once, _ := json.Marshal(postilon.SkipRepeatsStepConfig{Skip: "for", Duration: "7 days"})
save, _ := json.Marshal(postilon.ContactUpdateStepConfig{Properties: map[string]any{"plan": postilon.AutomationVariable{Var: "event.plan"}}})
stop, _ := json.Marshal(postilon.TopicUpdateStepConfig{TopicID: "top_…", Subscription: "opt_out"})
wait, _ := json.Marshal(postilon.WaitForEventStepConfig{EventName: "payment.succeeded", Timeout: "3 days"})
steps := []postilon.AutomationStep{
	{Key: "once", Type: "skip_repeats", Config: once},
	{Key: "save_plan", Type: "contact_update", Config: save},
	{Key: "stop_tips", Type: "topic_update", Config: stop},
	{Key: "wait_payment", Type: "wait_for_event", Config: wait},
	{Key: "paid", Type: "condition", Config: json.RawMessage(`{"type": "rule", "field": "wait_events.payment.succeeded", "operator": "exists"}`), Branches: &postilon.AutomationStepBranches{ /* … */ }},
}
```

While it waits, the run's step has `Status` `waiting`, the `EventName` and the time it waits `Until`; afterwards the `Reason` `received` or `timed_out`. `RetryRun` retries a `failed` run as a new run (once, within 30 days, if it sent no email) or a `quota_exceeded` run at once, and returns the run that goes on; the new run has `RetryOf`, the failed one `RetriedRunID`. It can send real email.

[Exit events](https://postilon.com/docs/automations#exit-events) end a contact's run early, wherever it is, with the `Status` `exited`:

```go
_, err := client.Automations.Update(ctx, "aut_…", &postilon.UpdateAutomationParams{
	ExitEvents: &[]postilon.AutomationExitEvent{{EventName: "order.paid"}},
})
```

## API keys and credits

The `Token` of a new API key is returned only once, so store it right away:

```go
created, err := client.APIKeys.Create(ctx, &postilon.CreateAPIKeyParams{
	Name:   "Billing service",
	Scope:  "sending_access",
	Stream: "receipts",
})
// created.Token: "ps_live_…"; created.APIKey.ID: "key_…"
sent, err := client.Emails.List(ctx, &postilon.ListEmailsParams{APIKeyID: created.APIKey.ID})
```

`CreateAPIKeyParams` also takes `Environment` (`live` or `test`), `ExpiresInDays` and `DomainID`, which lets the key send only from that domain. With the scope `custom`, `Permissions` such as `map[string]string{"emails": "write", "domains": "read"}` open only those [parts of the API](https://postilon.com/docs/api#key-permissions). A key cannot create one that may do more than itself (`403 insufficient_scope`). `Revoke` stops a key at once.

`client.Credits.Get` returns the `Plan` with its `Emails` and `Used` this month, the `CreditBalance` for emails beyond it, the `NextExpiry` and `LiveSent24h`, and `ListLedger` every change of the balance, newest first. Plans and credits are bought in the dashboard.

## Inboxes

An [inbox](https://postilon.com/docs/inboxes) keeps the mail to one address on an inbound domain in threads. Name it by its ID or its address:

```go
inbox := "support@reply.acme.com"
threads, err := client.Inboxes.ListThreads(ctx, inbox, &postilon.ListThreadsParams{Read: postilon.Bool(false)})
for _, thread := range threads.Data {
	emails, err := client.Inboxes.ListThreadEmails(ctx, inbox, thread.ID)
	if err != nil {
		return err
	}
	last := emails.Data[len(emails.Data)-1]
	_, err = client.Inboxes.Reply(ctx, inbox, thread.ID, last.ID, &postilon.ReplyParams{
		Text:           "Thanks, we are on it.",
		IdempotencyKey: "reply-" + last.ID,
	})
	if err != nil {
		return err
	}
	if _, err := client.Inboxes.UpdateThread(ctx, inbox, thread.ID, &postilon.UpdateThreadParams{Folder: "archive"}); err != nil {
		return err
	}
}
```

`client.Inboxes.SendEmail` starts a new thread, `Forward` sends a message on with its attachments, and `CreateDraft` saves a reply or a new email that your team can change before `SendDraft`. `UpdateThread` with `AssigneeEmail` assigns a thread to a member. Sending from an inbox needs a live key and costs one credit per recipient.

## License

MIT, see [LICENSE](./LICENSE).
