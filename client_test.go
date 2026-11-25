package postilon

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"sync"
	"testing"
	"time"
)

const testKey = "ps_test_abc123"

// call is one request the fake API received.
type call struct {
	Method     string
	RequestURI string
	Path       string
	Query      url.Values
	Header     http.Header
	Body       []byte
}

// fakeAPI is a local HTTP server that records each request and answers with respond(call).
type fakeAPI struct {
	*httptest.Server
	mu      sync.Mutex
	calls   []call
	respond func(call) (int, http.Header, string)
}

func newFakeAPI(t *testing.T) *fakeAPI {
	t.Helper()
	api := &fakeAPI{respond: func(call) (int, http.Header, string) { return 200, nil, `{"ok":true}` }}
	api.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		c := call{Method: r.Method, RequestURI: r.RequestURI, Path: r.URL.Path, Query: r.URL.Query(), Header: r.Header, Body: body}
		api.mu.Lock()
		api.calls = append(api.calls, c)
		respond := api.respond
		api.mu.Unlock()
		status, header, out := respond(c)
		if header == nil {
			w.Header().Set("Content-Type", "application/json")
		}
		for k, v := range header {
			w.Header()[k] = v
		}
		w.WriteHeader(status)
		io.WriteString(w, out)
	}))
	t.Cleanup(api.Close)
	return api
}

func (api *fakeAPI) setRespond(respond func(call) (int, http.Header, string)) {
	api.mu.Lock()
	defer api.mu.Unlock()
	api.respond = respond
}

func (api *fakeAPI) answer(status int, body string) {
	api.setRespond(func(call) (int, http.Header, string) { return status, nil, body })
}

func (api *fakeAPI) only(t *testing.T) call {
	t.Helper()
	api.mu.Lock()
	defer api.mu.Unlock()
	if len(api.calls) != 1 {
		t.Fatalf("got %d requests, want 1", len(api.calls))
	}
	c := api.calls[0]
	api.calls = nil
	return c
}

func (api *fakeAPI) client(opts ...Option) *Client {
	return NewClient(testKey, append([]Option{WithBaseURL(api.URL + "/")}, opts...)...)
}

// sameJSON reports whether two JSON documents hold the same values, whatever their key order.
func sameJSON(t *testing.T, got, want []byte) bool {
	t.Helper()
	var g, w any
	if err := json.Unmarshal(got, &g); err != nil {
		t.Fatalf("invalid JSON %s: %v", got, err)
	}
	if err := json.Unmarshal(want, &w); err != nil {
		t.Fatalf("invalid JSON %s: %v", want, err)
	}
	return reflect.DeepEqual(g, w)
}

// Responses as the server writes them, with every field set, so that decoding and encoding
// them again gives the same JSON only when every field and JSON name is right.
const (
	sendResponseJSON = `{"id":"msg_1","status":"queued","from":"Acme <hello@acme.com>","to":["jane@example.com"],"environment":"test","credits_used":0,"scheduled_at":null,"created_at":"2026-10-25T10:00:00Z"}`
	batchJSON        = `{"object":"batch_result","count":1,"data":[{"id":"msg_1","to":"b@example.com","status":"queued"}]}`
	emailJSON        = `{"id":"msg_1","workspace_id":"ws_1","from":"Acme <hello@acme.com>","to":["jane@example.com"],"cc":["cc@example.com"],"bcc":["bcc@example.com"],"reply_to":"support@acme.com","subject":"Receipt","html":"<p>Hi</p>","text":"Hi","attachments":[{"filename":"a.pdf","content_type":"application/pdf","content":"JVBERi0="},{"file_id":"file_1","filename":"logo.png","content_type":"image/png","content_id":"logo"}],"variables":{"name":"Jane"},"headers":{"X-Entity-Ref-ID":"order-123"},"template_id":"tmpl_1","tags":[{"name":"category","value":"receipt"}],"status":"delivered","stream":"receipts","environment":"live","transport":"rest_api","source":"api","credits_used":1,"dkim_signed":true,"events":[{"id":"evt_1","email_id":"msg_1","event_type":"email.delivered","recipient":"jane@example.com","metadata":{"mx":"mx.example.com"},"occurred_at":"2026-10-25T10:00:03Z"}],"scheduled_at":"2026-10-25T09:00:00Z","sent_at":"2026-10-25T10:00:01Z","delivered_at":"2026-10-25T10:00:03Z","created_at":"2026-10-25T08:00:00Z","content_purged_at":"2026-11-24T08:00:00Z"}`
	domainJSON       = `{"id":"dom_1","workspace_id":"ws_1","domain_name":"acme.com","status":"verified","dkim_selector":"postilon","dkim_public_key":"MIIB","dmarc_record":"v=DMARC1; p=none","return_path_domain":"bounces.acme.com","dns_records":[{"type":"TXT","name":"postilon._domainkey.acme.com","value":"v=DKIM1; k=rsa; p=MIIB","purpose":"dkim","status":"verified","required":true},{"type":"TXT","name":"_dmarc.acme.com","value":"v=DMARC1; p=none","purpose":"dmarc","status":"pending","required":false}],"open_tracking_enabled":true,"click_tracking_enabled":false,"inbound_domain":"reply.acme.com","inbound_record":{"type":"MX","name":"reply.acme.com","value":"inbound.postilon.com","priority":10,"purpose":"inbound","status":"pending","required":false},"verified_at":"2026-10-25T10:00:00Z","created_at":"2026-10-25T09:00:00Z"}`
	verificationJSON = `{"domain":` + domainJSON + `,"dns_verification":{"dns_lookup_performed":true,"dkim_host":"postilon._domainkey.acme.com","dkim_found_in_dns":true,"return_path_found_in_dns":true,"dmarc_found_in_dns":false,"inbound_mx_found_in_dns":false,"mode":"verified"}}`
	templateJSON     = `{"id":"tmpl_1","workspace_id":"ws_1","name":"Welcome","subject_template":"Hi {{ name }}","html_template":"<p>Hi {{ name }}</p>","text_template":"Hi {{ name }}","variables":["name"],"updated_at":"2026-10-26T09:00:00Z","created_at":"2026-10-25T09:00:00Z"}`
	fileJSON         = `{"id":"file_1","workspace_id":"ws_1","filename":"a.pdf","content_type":"application/pdf","size_bytes":5,"expires_at":"2026-11-25T09:00:00Z","created_at":"2026-10-25T09:00:00Z"}`
	suppressionJSON  = `{"id":"sup_1","workspace_id":"ws_1","email_address":"jane@example.com","reason":"complaint","stream":"marketing","source_email_id":"msg_1","created_at":"2026-10-25T09:00:00Z"}`
	webhookJSON      = `{"id":"wh_1","workspace_id":"ws_1","url":"https://acme.com/hook","description":"Bounces","signing_secret":"whsec_abc","subscribed_events":["email.bounced"],"is_active":true,"created_at":"2026-10-25T09:00:00Z"}`
	deliveryJSON     = `{"id":"whd_1","webhook_id":"wh_1","workspace_id":"ws_1","url":"https://acme.com/hook","event_type":"webhook.test","payload":"{\"type\":\"webhook.test\"}","signature":"t=1761386403,v1=00","response_status":500,"attempt_count":2,"status":"pending","next_attempt_at":"2026-10-25T09:02:00Z","last_error":"HTTP 500","created_at":"2026-10-25T09:00:00Z"}`
	inboundJSON      = `{"id":"inb_1","workspace_id":"ws_1","domain_id":"dom_1","envelope_from":"jane@example.com","recipient":"support@reply.acme.com","remote_ip":"203.0.113.5","from":"Jane <jane@example.com>","to":["support@reply.acme.com"],"cc":["team@reply.acme.com"],"reply_to":"jane@example.com","subject":"Re: Receipt","message_id":"<a@example.com>","in_reply_to":"<msg_1@acme.com>","references":"<msg_1@acme.com>","text":"Thanks","html":"<p>Thanks</p>","headers":{"Subject":["Re: Receipt"]},"attachments":[{"filename":"logo.png","content_type":"image/png","size":48213,"content_id":"logo"}],"size_bytes":51234,"spf":"pass","dkim":"pass","dmarc":"fail","spam":true,"credits_used":1,"content_purged_at":"2026-11-26T09:00:00Z","created_at":"2026-10-27T09:00:00Z"}`
	streamJSON       = `{"name":"receipts","description":"Order receipts","default":false,"created_at":"2026-11-05T09:00:00Z"}`
	streamsJSON      = `{"object":"list","data":[{"name":"transactional","description":"Email that names no stream.","default":true,"created_at":"2026-10-01T09:00:00Z"},` + streamJSON + `],"count":2,"total":2,"has_more":false}`
	eventTypesJSON   = `{"data":["email.sent","email.delivered","email.opened","email.clicked","email.bounced","email.complained","email.failed","email.received"]}`
	deletedJSON      = `{"deleted":true}`
)

func listJSON(item string) string {
	return `{"object":"list","data":[` + item + `],"count":1,"total":3,"has_more":true}`
}

func TestSendEmail(t *testing.T) {
	api := newFakeAPI(t)
	api.answer(202, sendResponseJSON)
	scheduled := time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC)
	params := &SendEmailParams{
		From:        "Acme <hello@acme.com>",
		To:          []string{"jane@example.com"},
		Cc:          []string{"cc@example.com"},
		Bcc:         []string{"bcc@example.com"},
		ReplyTo:     "support@acme.com",
		Subject:     "Receipt",
		HTML:        "<p>Grüße 🎉</p>",
		Text:        "Hi",
		Headers:     map[string]string{"X-Entity-Ref-ID": "order-123"},
		Tags:        []Tag{{Name: "category", Value: "receipt"}},
		TemplateID:  "tmpl_1",
		Variables:   map[string]string{"name": "Jane"},
		ScheduledAt: &scheduled,
		Stream:      "receipts",
		Attachments: []Attachment{
			{Filename: "a.pdf", ContentType: "application/pdf", Content: []byte("%PDF-")},
			{FileID: "file_1"},
			{Filename: "logo.png", ContentType: "image/png", Content: []byte{0x89, 'P', 'N', 'G'}, ContentID: "logo"},
		},
		IdempotencyKey: "receipt-order-123",
	}

	res, err := api.client().Emails.Send(context.Background(), params)
	if err != nil {
		t.Fatal(err)
	}

	c := api.only(t)
	if c.Method != "POST" || c.RequestURI != "/v1/emails" {
		t.Errorf("request = %s %s", c.Method, c.RequestURI)
	}
	for name, want := range map[string]string{
		"Authorization":   "Bearer " + testKey,
		"Content-Type":    "application/json",
		"Accept":          "application/json",
		"Idempotency-Key": "receipt-order-123",
		"User-Agent":      "postilon-go/1.0.0",
	} {
		if got := c.Header.Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	wantBody := `{
		"from": "Acme <hello@acme.com>",
		"to": ["jane@example.com"],
		"cc": ["cc@example.com"],
		"bcc": ["bcc@example.com"],
		"reply_to": "support@acme.com",
		"subject": "Receipt",
		"html": "<p>Grüße 🎉</p>",
		"text": "Hi",
		"headers": {"X-Entity-Ref-ID": "order-123"},
		"tags": [{"name": "category", "value": "receipt"}],
		"template_id": "tmpl_1",
		"variables": {"name": "Jane"},
		"scheduled_at": "2026-11-01T09:00:00Z",
		"stream": "receipts",
		"attachments": [
			{"filename": "a.pdf", "content_type": "application/pdf", "content": "JVBERi0="},
			{"file_id": "file_1"},
			{"filename": "logo.png", "content_type": "image/png", "content": "iVBORw==", "content_id": "logo"}
		]
	}`
	if !sameJSON(t, c.Body, []byte(wantBody)) {
		t.Errorf("body = %s", c.Body)
	}

	want := &SendEmailResponse{
		ID: "msg_1", Status: "queued", From: "Acme <hello@acme.com>", To: []string{"jane@example.com"},
		Environment: "test", CreatedAt: time.Date(2026, 10, 25, 10, 0, 0, 0, time.UTC),
	}
	if !reflect.DeepEqual(res, want) {
		t.Errorf("response = %+v, want %+v", res, want)
	}
}

func TestSendEmailMinimal(t *testing.T) {
	api := newFakeAPI(t)
	api.answer(202, sendResponseJSON)
	_, err := api.client().Emails.Send(context.Background(), &SendEmailParams{From: "a@acme.com", To: []string{"b@example.com"}, Subject: "s"})
	if err != nil {
		t.Fatal(err)
	}
	c := api.only(t)
	if _, ok := c.Header["Idempotency-Key"]; ok {
		t.Error("Idempotency-Key sent without a key")
	}
	if !sameJSON(t, c.Body, []byte(`{"from":"a@acme.com","to":["b@example.com"],"subject":"s"}`)) {
		t.Errorf("body = %s", c.Body)
	}
}

func TestListQueryAndNoBodyOnGet(t *testing.T) {
	api := newFakeAPI(t)
	api.answer(200, listJSON(emailJSON))
	page, err := api.client().Emails.List(context.Background(), &ListEmailsParams{Status: "bounced", Q: "jane", Source: "api", Days: 7, Stream: "receipts", Limit: 50, Offset: 100})
	if err != nil {
		t.Fatal(err)
	}
	c := api.only(t)
	if c.Method != "GET" || c.Path != "/v1/emails" || len(c.Body) != 0 || c.Header.Get("Content-Type") != "" {
		t.Errorf("request = %s %s, body %q, Content-Type %q", c.Method, c.Path, c.Body, c.Header.Get("Content-Type"))
	}
	want := url.Values{"status": {"bounced"}, "q": {"jane"}, "source": {"api"}, "days": {"7"}, "stream": {"receipts"}, "limit": {"50"}, "offset": {"100"}}
	if !reflect.DeepEqual(c.Query, want) {
		t.Errorf("query = %v, want %v", c.Query, want)
	}
	if page.Count != 1 || page.Total != 3 || !page.HasMore || page.Object != "list" || len(page.Data) != 1 || page.Data[0].ID != "msg_1" {
		t.Errorf("page = %+v", page)
	}
}

func TestOmitsUnsetQueryParameters(t *testing.T) {
	api := newFakeAPI(t)
	client := api.client()
	if _, err := client.Webhooks.ListDeliveries(context.Background(), &ListWebhookDeliveriesParams{Limit: 10}); err != nil {
		t.Fatal(err)
	}
	if got := api.only(t).RequestURI; got != "/v1/webhooks/deliveries?limit=10" {
		t.Errorf("request URI = %s", got)
	}
	if _, err := client.Emails.List(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if got := api.only(t).RequestURI; got != "/v1/emails" {
		t.Errorf("request URI = %s", got)
	}
}

func TestEncodesIDs(t *testing.T) {
	api := newFakeAPI(t)
	if _, err := api.client().Emails.Get(context.Background(), "msg_a/b?c"); err != nil {
		t.Fatal(err)
	}
	if got := api.only(t).RequestURI; got != "/v1/emails/msg_a%2Fb%3Fc" {
		t.Errorf("request URI = %s", got)
	}
}

func TestMissingAPIKey(t *testing.T) {
	api := newFakeAPI(t)
	_, err := NewClient("", WithBaseURL(api.URL)).Emails.Get(context.Background(), "msg_1")
	if !errors.Is(err, ErrMissingAPIKey) {
		t.Errorf("err = %v, want ErrMissingAPIKey", err)
	}
	api.mu.Lock()
	defer api.mu.Unlock()
	if len(api.calls) != 0 {
		t.Error("a request was sent without an API key")
	}
}

func TestWithHTTPClient(t *testing.T) {
	api := newFakeAPI(t)
	used := false
	h := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		used = true
		return http.DefaultTransport.RoundTrip(r)
	})}
	if _, err := api.client(WithHTTPClient(h)).Domains.List(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if !used {
		t.Error("the given http.Client was not used")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestRoutes(t *testing.T) {
	ctx := context.Background()
	routes := []struct {
		name     string
		invoke   func(*Client) (any, error)
		method   string
		uri      string
		body     string // the JSON request body, or "" for none
		response string // the JSON response; the result must encode back to it
	}{
		{"Emails.SendBatch", func(c *Client) (any, error) {
			return c.Emails.SendBatch(ctx, &SendBatchParams{From: "a@acme.com", TemplateID: "tmpl_1", Stream: "receipts", Batch: []BatchEmail{{To: "b@example.com", Variables: map[string]string{"n": "1"}}, {To: "c@example.com"}}})
		}, "POST", "/v1/emails/batch", `{"from":"a@acme.com","template_id":"tmpl_1","stream":"receipts","batch":[{"to":"b@example.com","variables":{"n":"1"}},{"to":"c@example.com"}]}`, batchJSON},
		{"Emails.Get", func(c *Client) (any, error) { return c.Emails.Get(ctx, "msg_1") }, "GET", "/v1/emails/msg_1", "", emailJSON},
		{"Emails.List", func(c *Client) (any, error) { return c.Emails.List(ctx, nil) }, "GET", "/v1/emails", "", listJSON(emailJSON)},
		{"Emails.Cancel", func(c *Client) (any, error) { return c.Emails.Cancel(ctx, "msg_1") }, "POST", "/v1/emails/msg_1/cancel", "", emailJSON},

		{"Domains.Create", func(c *Client) (any, error) {
			return c.Domains.Create(ctx, &CreateDomainParams{DomainName: "acme.com"})
		}, "POST", "/v1/domains", `{"domain_name":"acme.com"}`, domainJSON},
		{"Domains.List", func(c *Client) (any, error) { return c.Domains.List(ctx, nil) }, "GET", "/v1/domains", "", listJSON(domainJSON)},
		{"Domains.Get", func(c *Client) (any, error) { return c.Domains.Get(ctx, "dom_1") }, "GET", "/v1/domains/dom_1", "", domainJSON},
		{"Domains.Verify", func(c *Client) (any, error) { return c.Domains.Verify(ctx, "dom_1") }, "POST", "/v1/domains/dom_1/verify", "", verificationJSON},
		{"Domains.Update tracking", func(c *Client) (any, error) {
			return c.Domains.Update(ctx, "dom_1", &UpdateDomainParams{OpenTrackingEnabled: Bool(false)})
		}, "PATCH", "/v1/domains/dom_1", `{"open_tracking_enabled":false}`, domainJSON},
		{"Domains.Update inbound on", func(c *Client) (any, error) {
			return c.Domains.Update(ctx, "dom_1", &UpdateDomainParams{InboundDomain: String("reply.acme.com")})
		}, "PATCH", "/v1/domains/dom_1", `{"inbound_domain":"reply.acme.com"}`, domainJSON},
		{"Domains.Update inbound off", func(c *Client) (any, error) {
			return c.Domains.Update(ctx, "dom_1", &UpdateDomainParams{InboundDomain: String("")})
		}, "PATCH", "/v1/domains/dom_1", `{"inbound_domain":""}`, domainJSON},
		{"Domains.Delete", func(c *Client) (any, error) { return nil, c.Domains.Delete(ctx, "dom_1") }, "DELETE", "/v1/domains/dom_1", "", deletedJSON},

		{"Templates.Create", func(c *Client) (any, error) {
			return c.Templates.Create(ctx, &CreateTemplateParams{Name: "Welcome", SubjectTemplate: "Hi {{ name }}"})
		}, "POST", "/v1/templates", `{"name":"Welcome","subject_template":"Hi {{ name }}"}`, templateJSON},
		{"Templates.List", func(c *Client) (any, error) { return c.Templates.List(ctx, &ListParams{Limit: 5}) }, "GET", "/v1/templates?limit=5", "", listJSON(templateJSON)},
		{"Templates.Get", func(c *Client) (any, error) { return c.Templates.Get(ctx, "tmpl_1") }, "GET", "/v1/templates/tmpl_1", "", templateJSON},
		{"Templates.Update", func(c *Client) (any, error) {
			return c.Templates.Update(ctx, "tmpl_1", &UpdateTemplateParams{HTMLTemplate: "<p/>"})
		}, "PATCH", "/v1/templates/tmpl_1", `{"html_template":"<p/>"}`, templateJSON},
		{"Templates.Delete", func(c *Client) (any, error) { return nil, c.Templates.Delete(ctx, "tmpl_1") }, "DELETE", "/v1/templates/tmpl_1", "", deletedJSON},

		{"Files.Upload", func(c *Client) (any, error) {
			return c.Files.Upload(ctx, &UploadFileParams{Filename: "a.pdf", ContentType: "application/pdf", Content: []byte("%PDF-")})
		}, "POST", "/v1/files", `{"filename":"a.pdf","content_type":"application/pdf","content":"JVBERi0="}`, fileJSON},
		{"Files.List", func(c *Client) (any, error) { return c.Files.List(ctx, nil) }, "GET", "/v1/files", "", listJSON(fileJSON)},
		{"Files.Delete", func(c *Client) (any, error) { return nil, c.Files.Delete(ctx, "file_1") }, "DELETE", "/v1/files/file_1", "", deletedJSON},

		{"Suppressions.List", func(c *Client) (any, error) { return c.Suppressions.List(ctx, &ListParams{Offset: 100}) }, "GET", "/v1/suppressions?offset=100", "", listJSON(suppressionJSON)},
		{"Suppressions.Create", func(c *Client) (any, error) {
			return c.Suppressions.Create(ctx, &CreateSuppressionParams{EmailAddress: "jane@example.com"})
		}, "POST", "/v1/suppressions", `{"email_address":"jane@example.com"}`, suppressionJSON},
		{"Suppressions.Create in a stream", func(c *Client) (any, error) {
			return c.Suppressions.Create(ctx, &CreateSuppressionParams{EmailAddress: "jane@example.com", Reason: "unsubscribe", Stream: "marketing"})
		}, "POST", "/v1/suppressions", `{"email_address":"jane@example.com","reason":"unsubscribe","stream":"marketing"}`, suppressionJSON},
		{"Suppressions.Delete", func(c *Client) (any, error) { return nil, c.Suppressions.Delete(ctx, "sup_1") }, "DELETE", "/v1/suppressions/sup_1", "", deletedJSON},

		{"Streams.List", func(c *Client) (any, error) { return c.Streams.List(ctx) }, "GET", "/v1/streams", "", streamsJSON},
		{"Streams.Create", func(c *Client) (any, error) {
			return c.Streams.Create(ctx, &CreateStreamParams{Name: "receipts", Description: "Order receipts"})
		}, "POST", "/v1/streams", `{"name":"receipts","description":"Order receipts"}`, streamJSON},
		{"Streams.Create without description", func(c *Client) (any, error) {
			return c.Streams.Create(ctx, &CreateStreamParams{Name: "receipts"})
		}, "POST", "/v1/streams", `{"name":"receipts"}`, streamJSON},
		{"Streams.Get", func(c *Client) (any, error) { return c.Streams.Get(ctx, "receipts") }, "GET", "/v1/streams/receipts", "", streamJSON},
		{"Streams.Update", func(c *Client) (any, error) {
			return c.Streams.Update(ctx, "receipts", &UpdateStreamParams{Description: "Order receipts"})
		}, "PATCH", "/v1/streams/receipts", `{"description":"Order receipts"}`, streamJSON},
		{"Streams.Update clearing the description", func(c *Client) (any, error) {
			return c.Streams.Update(ctx, "receipts", &UpdateStreamParams{})
		}, "PATCH", "/v1/streams/receipts", `{"description":""}`, streamJSON},
		{"Streams.Delete", func(c *Client) (any, error) { return nil, c.Streams.Delete(ctx, "receipts") }, "DELETE", "/v1/streams/receipts", "", deletedJSON},

		{"Webhooks.Create", func(c *Client) (any, error) {
			return c.Webhooks.Create(ctx, &CreateWebhookParams{URL: "https://acme.com/hook", SubscribedEvents: []string{"email.bounced"}})
		}, "POST", "/v1/webhooks", `{"url":"https://acme.com/hook","subscribed_events":["email.bounced"]}`, webhookJSON},
		{"Webhooks.List", func(c *Client) (any, error) { return c.Webhooks.List(ctx, nil) }, "GET", "/v1/webhooks", "", listJSON(webhookJSON)},
		{"Webhooks.Get", func(c *Client) (any, error) { return c.Webhooks.Get(ctx, "wh_1") }, "GET", "/v1/webhooks/wh_1", "", webhookJSON},
		{"Webhooks.Update", func(c *Client) (any, error) {
			return c.Webhooks.Update(ctx, "wh_1", &UpdateWebhookParams{IsActive: Bool(false), Description: String("")})
		}, "PATCH", "/v1/webhooks/wh_1", `{"is_active":false,"description":""}`, webhookJSON},
		{"Webhooks.Delete", func(c *Client) (any, error) { return nil, c.Webhooks.Delete(ctx, "wh_1") }, "DELETE", "/v1/webhooks/wh_1", "", deletedJSON},
		{"Webhooks.Test", func(c *Client) (any, error) { return c.Webhooks.Test(ctx, "wh_1") }, "POST", "/v1/webhooks/wh_1/test", "", deliveryJSON},
		{"Webhooks.ListEventTypes", func(c *Client) (any, error) {
			types, err := c.Webhooks.ListEventTypes(ctx)
			return map[string][]string{"data": types}, err
		}, "GET", "/v1/webhooks/events", "", eventTypesJSON},
		{"Webhooks.ListDeliveries", func(c *Client) (any, error) {
			return c.Webhooks.ListDeliveries(ctx, &ListWebhookDeliveriesParams{WebhookID: "wh_1"})
		}, "GET", "/v1/webhooks/deliveries?webhook_id=wh_1", "", listJSON(deliveryJSON)},
		{"Webhooks.ReplayDelivery", func(c *Client) (any, error) { return c.Webhooks.ReplayDelivery(ctx, "whd_1") }, "POST", "/v1/webhooks/deliveries/whd_1/replay", "", deliveryJSON},

		{"Inbound.List", func(c *Client) (any, error) { return c.Inbound.List(ctx, &ListInboundParams{Q: "order", Limit: 10}) }, "GET", "/v1/inbound?limit=10&q=order", "", listJSON(inboundJSON)},
		{"Inbound.Get", func(c *Client) (any, error) { return c.Inbound.Get(ctx, "inb_1") }, "GET", "/v1/inbound/inb_1", "", inboundJSON},
	}

	api := newFakeAPI(t)
	client := api.client()
	for _, r := range routes {
		t.Run(r.name, func(t *testing.T) {
			api.answer(200, r.response)
			got, err := r.invoke(client)
			if err != nil {
				t.Fatal(err)
			}
			c := api.only(t)
			if c.Method != r.method || c.RequestURI != r.uri {
				t.Errorf("request = %s %s, want %s %s", c.Method, c.RequestURI, r.method, r.uri)
			}
			if c.Header.Get("Authorization") != "Bearer "+testKey || c.Header.Get("User-Agent") != "postilon-go/1.0.0" {
				t.Errorf("headers = %v", c.Header)
			}
			if _, ok := c.Header["Idempotency-Key"]; ok {
				t.Error("Idempotency-Key sent")
			}
			if r.body == "" {
				if len(c.Body) != 0 || c.Header.Get("Content-Type") != "" {
					t.Errorf("body %q with Content-Type %q, want none", c.Body, c.Header.Get("Content-Type"))
				}
			} else {
				if !sameJSON(t, c.Body, []byte(r.body)) {
					t.Errorf("body = %s, want %s", c.Body, r.body)
				}
				if ct := c.Header.Get("Content-Type"); ct != "application/json" {
					t.Errorf("Content-Type = %q", ct)
				}
			}
			if got == nil { // a delete
				return
			}
			encoded, err := json.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}
			if !sameJSON(t, encoded, []byte(r.response)) {
				t.Errorf("decoded response encodes as\n%s\nwant\n%s", encoded, r.response)
			}
		})
	}
}

func TestDecodedTypes(t *testing.T) {
	api := newFakeAPI(t)
	client := api.client()
	ctx := context.Background()

	api.answer(200, emailJSON)
	email, err := client.Emails.Get(ctx, "msg_1")
	if err != nil {
		t.Fatal(err)
	}
	if string(email.Attachments[0].Content) != "%PDF-" || email.Events[0].OccurredAt != time.Date(2026, 10, 25, 10, 0, 3, 0, time.UTC) || !email.DKIMSigned || email.Source != "api" || email.Stream != "receipts" {
		t.Errorf("email = %+v", email)
	}

	api.answer(200, verificationJSON)
	v, err := client.Domains.Verify(ctx, "dom_1")
	if err != nil {
		t.Fatal(err)
	}
	if v.DNSVerification.Mode != "verified" || v.DNSVerification.InboundMXFoundInDNS == nil || *v.DNSVerification.InboundMXFoundInDNS ||
		v.Domain.InboundRecord == nil || *v.Domain.InboundRecord.Priority != 10 || v.Domain.DNSRecords[0].Priority != nil {
		t.Errorf("verification = %+v", v)
	}

	api.answer(200, inboundJSON)
	in, err := client.Inbound.Get(ctx, "inb_1")
	if err != nil {
		t.Fatal(err)
	}
	if in.Headers["Subject"][0] != "Re: Receipt" || in.Attachments[0].Size != 48213 || !in.Spam || in.ContentPurgedAt == nil {
		t.Errorf("inbound = %+v", in)
	}
}

func TestErrors(t *testing.T) {
	send := func(c *Client) error {
		_, err := c.Emails.Send(context.Background(), &SendEmailParams{From: "a@acme.com", To: []string{"b@example.com"}, Subject: "s"})
		return err
	}
	tests := []struct {
		name   string
		status int
		header http.Header
		body   string
		want   Error
	}{
		{"code and message", 403, nil,
			`{"error":{"code":"domain_not_verified","message":"Sender domain acme.com is not verified in this workspace."}}`,
			Error{Status: 403, Code: "domain_not_verified", Message: "Sender domain acme.com is not verified in this workspace."}},
		{"rate limit reset", 429, http.Header{"X-Ratelimit-Limit": {"100"}, "X-Ratelimit-Remaining": {"0"}, "X-Ratelimit-Reset": {"1761386404"}},
			`{"error":{"code":"rate_limit_exceeded","message":"Rate limit of 100 requests per second exceeded."}}`,
			Error{Status: 429, Code: "rate_limit_exceeded", Message: "Rate limit of 100 requests per second exceeded.", RateLimitReset: 1761386404}},
		{"no reset for daily limit", 429, http.Header{"X-Ratelimit-Reset": {"1761386404"}},
			`{"error":{"code":"daily_limit_reached","message":"Daily limit reached."}}`,
			Error{Status: 429, Code: "daily_limit_reached", Message: "Daily limit reached."}},
		{"non-JSON body", 502, http.Header{"Content-Type": {"text/html"}}, "<html>Bad gateway</html>",
			Error{Status: 502, Code: "http_error", Message: "HTTP 502"}},
		{"stream restricted", 403, nil,
			`{"error":{"code":"stream_restricted","message":"This API key is restricted to the stream receipts."}}`,
			Error{Status: 403, Code: "stream_restricted", Message: "This API key is restricted to the stream receipts."}},
		{"code that is not a string", 500, nil, `{"error":{"code":5,"message":"x"}}`,
			Error{Status: 500, Code: "http_error", Message: "HTTP 500"}},
		{"empty message", 400, nil, `{"error":{"code":"validation_error","message":""}}`,
			Error{Status: 400, Code: "validation_error", Message: "HTTP 400"}},
	}
	api := newFakeAPI(t)
	client := api.client()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api.setRespond(func(call) (int, http.Header, string) { return tt.status, tt.header, tt.body })
			err := send(client)
			var perr *Error
			if !errors.As(err, &perr) {
				t.Fatalf("err = %#v, want *Error", err)
			}
			if *perr != tt.want {
				t.Errorf("err = %+v, want %+v", *perr, tt.want)
			}
			api.only(t)
		})
	}

	msg := (&Error{Status: 403, Code: "domain_not_verified", Message: "Not verified."}).Error()
	if msg != "postilon: 403 domain_not_verified: Not verified." {
		t.Errorf("Error() = %q", msg)
	}
}

func TestNetworkErrorsPassThrough(t *testing.T) {
	api := newFakeAPI(t)
	client := api.client()
	api.Close()
	_, err := client.Emails.Get(context.Background(), "msg_1")
	var urlErr *url.Error
	var perr *Error
	if !errors.As(err, &urlErr) || errors.As(err, &perr) {
		t.Errorf("err = %#v, want the http.Client's *url.Error", err)
	}
}

func TestContextCancel(t *testing.T) {
	api := newFakeAPI(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := api.client().Emails.Get(ctx, "msg_1")
	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
}

func TestInboundDownloads(t *testing.T) {
	api := newFakeAPI(t)
	payload := []byte{0, 255, 1, 128}
	message := []byte("Subject: hi\r\n\r\nGrüße")
	api.setRespond(func(c call) (int, http.Header, string) {
		if c.Path == "/v1/inbound/inb_1/raw" {
			return 200, http.Header{"Content-Type": {"message/rfc822"}}, string(message)
		}
		return 200, http.Header{"Content-Type": {"application/octet-stream"}}, string(payload)
	})
	client := api.client()

	got, err := client.Inbound.Attachment(context.Background(), "inb_1", 2)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, payload) {
		t.Errorf("attachment = %v, want %v", got, payload)
	}
	if c := api.only(t); c.Method != "GET" || c.RequestURI != "/v1/inbound/inb_1/attachments/2" {
		t.Errorf("request = %s %s", c.Method, c.RequestURI)
	}

	raw, err := client.Inbound.Raw(context.Background(), "inb_1")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(raw, message) {
		t.Errorf("raw = %q, want %q", raw, message)
	}
	if c := api.only(t); c.RequestURI != "/v1/inbound/inb_1/raw" {
		t.Errorf("request URI = %s", c.RequestURI)
	}
}

func TestInboundContentPurged(t *testing.T) {
	api := newFakeAPI(t)
	api.answer(410, `{"error":{"code":"content_purged","message":"Deleted after 30 days."}}`)
	_, err := api.client().Inbound.Attachment(context.Background(), "inb_1", 0)
	var perr *Error
	if !errors.As(err, &perr) || perr.Status != 410 || perr.Code != "content_purged" {
		t.Errorf("err = %v, want 410 content_purged", err)
	}
}

func TestWebhookEventData(t *testing.T) {
	body := []byte(`{"id":"evt_7","type":"email.received","created_at":"2026-10-27T09:14:02Z","workspace_id":"ws_1","data":{"inbound_id":"inb_1","from":"jane@example.com","to":["support@reply.acme.com"],"cc":[],"reply_to":"","recipient":"support@reply.acme.com","subject":"Re: Receipt","message_id":"<a@example.com>","in_reply_to":"<msg_1@acme.com>","text":"Thanks","html":"<p>Thanks</p>","body_truncated":false,"attachments":[{"filename":"photo.jpg","content_type":"image/jpeg","size":48213}],"auth":{"spf":"pass","dkim":"pass","dmarc":"fail"},"spam":true,"received_at":"2026-10-27T09:14:02Z"}}`)
	var event WebhookEvent
	if err := json.Unmarshal(body, &event); err != nil {
		t.Fatal(err)
	}
	var data InboundEventData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		t.Fatal(err)
	}
	if event.Type != "email.received" || data.InboundID != "inb_1" || data.Auth.DMARC != "fail" || !data.Spam || data.Attachments[0].Size != 48213 {
		t.Errorf("event = %+v, data = %+v", event, data)
	}

	body = []byte(`{"id":"evt_2","type":"email.bounced","created_at":"2026-10-25T10:00:03Z","workspace_id":"ws_1","data":{"email_id":"msg_1","from":"a@acme.com","to":["jane@example.com"],"subject":"Hi","recipient":"jane@example.com","status":"bounced","metadata":{"reason":"suppressed"},"tags":null,"stream":"receipts"}}`)
	if err := json.Unmarshal(body, &event); err != nil {
		t.Fatal(err)
	}
	var emailData EmailEventData
	if err := json.Unmarshal(event.Data, &emailData); err != nil {
		t.Fatal(err)
	}
	if emailData.EmailID != "msg_1" || emailData.Metadata["reason"] != "suppressed" || emailData.Status != "bounced" || emailData.Stream != "receipts" {
		t.Errorf("data = %+v", emailData)
	}
}
