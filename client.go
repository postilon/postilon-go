// Package postilon is a client for the Postilon transactional email API
// (https://postilon.com/docs).
//
//	client := postilon.NewClient(os.Getenv("POSTILON_API_KEY"))
//	email, err := client.Emails.Send(ctx, &postilon.SendEmailParams{
//		From:    "Acme <hello@acme.com>",
//		To:      []string{"jane@example.com"},
//		Subject: "Hi",
//		Text:    "Hello",
//	})
//
// Every method takes a context and returns the decoded response, or an error: a *Error when the
// API answered with one, or the error the http.Client returned.
package postilon

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	// Version is the version of this package.
	Version = "1.0.0"
	// DefaultBaseURL is the address of the Postilon API.
	DefaultBaseURL = "https://api.postilon.com"

	userAgent = "postilon-go/" + Version
)

// Client is a Postilon API client. It is safe for concurrent use.
type Client struct {
	Emails       *Emails
	Domains      *Domains
	Templates    *Templates
	Files        *Files
	Suppressions *Suppressions
	Streams      *Streams
	Webhooks     *Webhooks
	Inbound      *Inbound

	apiKey     string
	baseURL    string
	httpClient *http.Client
}

// Option changes a Client made by NewClient.
type Option func(*Client)

// WithBaseURL sends requests to another address than DefaultBaseURL, such as
// http://localhost:8080.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURL = baseURL }
}

// WithHTTPClient sends requests with h instead of a client with a 30-second timeout.
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) { c.httpClient = h }
}

// NewClient returns a client for the API key, a ps_live_… or ps_test_… key. Without a key,
// every call returns ErrMissingAPIKey.
func NewClient(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:     apiKey,
		baseURL:    DefaultBaseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
	for _, opt := range opts {
		opt(c)
	}
	c.baseURL = strings.TrimRight(c.baseURL, "/")
	c.Emails = &Emails{c}
	c.Domains = &Domains{c}
	c.Templates = &Templates{c}
	c.Files = &Files{c}
	c.Suppressions = &Suppressions{c}
	c.Streams = &Streams{c}
	c.Webhooks = &Webhooks{c}
	c.Inbound = &Inbound{c}
	return c
}

// request sends one API request. A non-nil body is sent as JSON. A successful response is
// decoded into out when out is not nil, and its body is returned as well.
func (c *Client) request(ctx context.Context, method, path string, query url.Values, body any, idempotencyKey string, out any) ([]byte, error) {
	if c.apiKey == "" {
		return nil, ErrMissingAPIKey
	}
	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return nil, errorFromResponse(res.StatusCode, res.Header, data)
	}
	if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			return nil, err
		}
	}
	return data, nil
}

// do sends a request and decodes its JSON response into a new T.
func do[T any](ctx context.Context, c *Client, method, path string, query url.Values, body any) (*T, error) {
	out := new(T)
	if _, err := c.request(ctx, method, path, query, body, "", out); err != nil {
		return nil, err
	}
	return out, nil
}

// pathID escapes an ID for a URL path.
func pathID(id string) string { return url.PathEscape(id) }

// pageQuery adds limit and offset to q when they are set.
func pageQuery(q url.Values, limit, offset int) url.Values {
	if limit != 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	if offset != 0 {
		q.Set("offset", strconv.Itoa(offset))
	}
	return q
}

func listQuery(p *ListParams) url.Values {
	if p == nil {
		return nil
	}
	return pageQuery(url.Values{}, p.Limit, p.Offset)
}

// Emails sends and reads emails.
type Emails struct{ c *Client }

// Send sends an email (POST /v1/emails). Set params.IdempotencyKey so a retry never sends twice.
func (r *Emails) Send(ctx context.Context, params *SendEmailParams) (*SendEmailResponse, error) {
	out := new(SendEmailResponse)
	if _, err := r.c.request(ctx, http.MethodPost, "/v1/emails", nil, params, params.IdempotencyKey, out); err != nil {
		return nil, err
	}
	return out, nil
}

// SendBatch sends up to 100 emails, all or nothing (POST /v1/emails/batch).
func (r *Emails) SendBatch(ctx context.Context, params *SendBatchParams) (*SendBatchResponse, error) {
	return do[SendBatchResponse](ctx, r.c, http.MethodPost, "/v1/emails/batch", nil, params)
}

// Get returns an email with its events.
func (r *Emails) Get(ctx context.Context, emailID string) (*Email, error) {
	return do[Email](ctx, r.c, http.MethodGet, "/v1/emails/"+pathID(emailID), nil, nil)
}

// List returns emails, newest first. params may be nil.
func (r *Emails) List(ctx context.Context, params *ListEmailsParams) (*List[Email], error) {
	var q url.Values
	if params != nil {
		q = pageQuery(url.Values{}, params.Limit, params.Offset)
		if params.Status != "" {
			q.Set("status", params.Status)
		}
		if params.Q != "" {
			q.Set("q", params.Q)
		}
		if params.Source != "" {
			q.Set("source", params.Source)
		}
		if params.Days != 0 {
			q.Set("days", strconv.Itoa(params.Days))
		}
		if params.Stream != "" {
			q.Set("stream", params.Stream)
		}
	}
	return do[List[Email]](ctx, r.c, http.MethodGet, "/v1/emails", q, nil)
}

// Cancel cancels a queued or scheduled email. Once delivery started it fails with
// 409 cannot_cancel.
func (r *Emails) Cancel(ctx context.Context, emailID string) (*Email, error) {
	return do[Email](ctx, r.c, http.MethodPost, "/v1/emails/"+pathID(emailID)+"/cancel", nil, nil)
}

// Domains manages sending domains.
type Domains struct{ c *Client }

// Create adds a domain; add its DNSRecords at your DNS provider, then call Verify.
func (r *Domains) Create(ctx context.Context, params *CreateDomainParams) (*Domain, error) {
	return do[Domain](ctx, r.c, http.MethodPost, "/v1/domains", nil, params)
}

// List returns the domains. params may be nil.
func (r *Domains) List(ctx context.Context, params *ListParams) (*List[Domain], error) {
	return do[List[Domain]](ctx, r.c, http.MethodGet, "/v1/domains", listQuery(params), nil)
}

// Get returns a domain with its DNS records.
func (r *Domains) Get(ctx context.Context, domainID string) (*Domain, error) {
	return do[Domain](ctx, r.c, http.MethodGet, "/v1/domains/"+pathID(domainID), nil, nil)
}

// Verify checks the domain's DNS records now.
func (r *Domains) Verify(ctx context.Context, domainID string) (*DomainVerification, error) {
	return do[DomainVerification](ctx, r.c, http.MethodPost, "/v1/domains/"+pathID(domainID)+"/verify", nil, nil)
}

// Update turns open or click tracking on or off, or inbound email.
func (r *Domains) Update(ctx context.Context, domainID string, params *UpdateDomainParams) (*Domain, error) {
	return do[Domain](ctx, r.c, http.MethodPatch, "/v1/domains/"+pathID(domainID), nil, params)
}

// Delete removes a domain.
func (r *Domains) Delete(ctx context.Context, domainID string) error {
	_, err := r.c.request(ctx, http.MethodDelete, "/v1/domains/"+pathID(domainID), nil, nil, "", nil)
	return err
}

// Templates manages email templates.
type Templates struct{ c *Client }

// Create creates a template.
func (r *Templates) Create(ctx context.Context, params *CreateTemplateParams) (*Template, error) {
	return do[Template](ctx, r.c, http.MethodPost, "/v1/templates", nil, params)
}

// List returns the templates. params may be nil.
func (r *Templates) List(ctx context.Context, params *ListParams) (*List[Template], error) {
	return do[List[Template]](ctx, r.c, http.MethodGet, "/v1/templates", listQuery(params), nil)
}

// Get returns a template.
func (r *Templates) Get(ctx context.Context, templateID string) (*Template, error) {
	return do[Template](ctx, r.c, http.MethodGet, "/v1/templates/"+pathID(templateID), nil, nil)
}

// Update changes a template.
func (r *Templates) Update(ctx context.Context, templateID string, params *UpdateTemplateParams) (*Template, error) {
	return do[Template](ctx, r.c, http.MethodPatch, "/v1/templates/"+pathID(templateID), nil, params)
}

// Delete deletes a template.
func (r *Templates) Delete(ctx context.Context, templateID string) error {
	_, err := r.c.request(ctx, http.MethodDelete, "/v1/templates/"+pathID(templateID), nil, nil, "", nil)
	return err
}

// Files manages uploaded attachments.
type Files struct{ c *Client }

// Upload uploads an attachment to reuse in many emails as Attachment{FileID: file.ID}.
func (r *Files) Upload(ctx context.Context, params *UploadFileParams) (*File, error) {
	return do[File](ctx, r.c, http.MethodPost, "/v1/files", nil, params)
}

// List returns the uploaded files. params may be nil.
func (r *Files) List(ctx context.Context, params *ListParams) (*List[File], error) {
	return do[List[File]](ctx, r.c, http.MethodGet, "/v1/files", listQuery(params), nil)
}

// Delete deletes a file.
func (r *Files) Delete(ctx context.Context, fileID string) error {
	_, err := r.c.request(ctx, http.MethodDelete, "/v1/files/"+pathID(fileID), nil, nil, "", nil)
	return err
}

// Suppressions manages the addresses Postilon does not send to.
type Suppressions struct{ c *Client }

// List returns the suppressed addresses. params may be nil.
func (r *Suppressions) List(ctx context.Context, params *ListParams) (*List[Suppression], error) {
	return do[List[Suppression]](ctx, r.c, http.MethodGet, "/v1/suppressions", listQuery(params), nil)
}

// Create suppresses an address.
func (r *Suppressions) Create(ctx context.Context, params *CreateSuppressionParams) (*Suppression, error) {
	return do[Suppression](ctx, r.c, http.MethodPost, "/v1/suppressions", nil, params)
}

// Delete removes a suppression (sup_…), so the address can be sent to again.
func (r *Suppressions) Delete(ctx context.Context, suppressionID string) error {
	_, err := r.c.request(ctx, http.MethodDelete, "/v1/suppressions/"+pathID(suppressionID), nil, nil, "", nil)
	return err
}

// Streams manages sending streams, which separate part of a workspace's email.
type Streams struct{ c *Client }

// List returns every stream, the default (transactional) first.
func (r *Streams) List(ctx context.Context) (*List[Stream], error) {
	return do[List[Stream]](ctx, r.c, http.MethodGet, "/v1/streams", nil, nil)
}

// Create creates a stream. A name in use fails with 409 stream_exists.
func (r *Streams) Create(ctx context.Context, params *CreateStreamParams) (*Stream, error) {
	return do[Stream](ctx, r.c, http.MethodPost, "/v1/streams", nil, params)
}

// Get returns a stream by name.
func (r *Streams) Get(ctx context.Context, name string) (*Stream, error) {
	return do[Stream](ctx, r.c, http.MethodGet, "/v1/streams/"+pathID(name), nil, nil)
}

// Update changes a stream's description.
func (r *Streams) Update(ctx context.Context, name string, params *UpdateStreamParams) (*Stream, error) {
	return do[Stream](ctx, r.c, http.MethodPatch, "/v1/streams/"+pathID(name), nil, params)
}

// Delete deletes a stream. While an active API key sends in it, this fails with
// 409 stream_in_use.
func (r *Streams) Delete(ctx context.Context, name string) error {
	_, err := r.c.request(ctx, http.MethodDelete, "/v1/streams/"+pathID(name), nil, nil, "", nil)
	return err
}

// Webhooks manages webhook endpoints and their deliveries.
type Webhooks struct{ c *Client }

// Create adds an endpoint. The response's SigningSecret is the key for VerifyWebhookSignature.
func (r *Webhooks) Create(ctx context.Context, params *CreateWebhookParams) (*Webhook, error) {
	return do[Webhook](ctx, r.c, http.MethodPost, "/v1/webhooks", nil, params)
}

// List returns the endpoints. params may be nil.
func (r *Webhooks) List(ctx context.Context, params *ListParams) (*List[Webhook], error) {
	return do[List[Webhook]](ctx, r.c, http.MethodGet, "/v1/webhooks", listQuery(params), nil)
}

// Get returns an endpoint.
func (r *Webhooks) Get(ctx context.Context, webhookID string) (*Webhook, error) {
	return do[Webhook](ctx, r.c, http.MethodGet, "/v1/webhooks/"+pathID(webhookID), nil, nil)
}

// Update changes an endpoint.
func (r *Webhooks) Update(ctx context.Context, webhookID string, params *UpdateWebhookParams) (*Webhook, error) {
	return do[Webhook](ctx, r.c, http.MethodPatch, "/v1/webhooks/"+pathID(webhookID), nil, params)
}

// Delete removes an endpoint.
func (r *Webhooks) Delete(ctx context.Context, webhookID string) error {
	_, err := r.c.request(ctx, http.MethodDelete, "/v1/webhooks/"+pathID(webhookID), nil, nil, "", nil)
	return err
}

// Test sends a webhook.test event to the endpoint.
func (r *Webhooks) Test(ctx context.Context, webhookID string) (*WebhookDelivery, error) {
	return do[WebhookDelivery](ctx, r.c, http.MethodPost, "/v1/webhooks/"+pathID(webhookID)+"/test", nil, nil)
}

// ListEventTypes returns the event types an endpoint can subscribe to.
func (r *Webhooks) ListEventTypes(ctx context.Context) ([]string, error) {
	out, err := do[struct {
		Data []string `json:"data"`
	}](ctx, r.c, http.MethodGet, "/v1/webhooks/events", nil, nil)
	if err != nil {
		return nil, err
	}
	return out.Data, nil
}

// ListDeliveries returns recent deliveries, of one endpoint when params.WebhookID is set.
// params may be nil.
func (r *Webhooks) ListDeliveries(ctx context.Context, params *ListWebhookDeliveriesParams) (*List[WebhookDelivery], error) {
	var q url.Values
	if params != nil {
		q = pageQuery(url.Values{}, params.Limit, params.Offset)
		if params.WebhookID != "" {
			q.Set("webhook_id", params.WebhookID)
		}
	}
	return do[List[WebhookDelivery]](ctx, r.c, http.MethodGet, "/v1/webhooks/deliveries", q, nil)
}

// ReplayDelivery sends a delivery again, as a new delivery.
func (r *Webhooks) ReplayDelivery(ctx context.Context, deliveryID string) (*WebhookDelivery, error) {
	return do[WebhookDelivery](ctx, r.c, http.MethodPost, "/v1/webhooks/deliveries/"+pathID(deliveryID)+"/replay", nil, nil)
}

// VerifySignature is VerifyWebhookSignature.
func (r *Webhooks) VerifySignature(rawBody []byte, header, secret string, opts ...VerifyOption) bool {
	return VerifyWebhookSignature(rawBody, header, secret, opts...)
}

// Inbound reads email received on an inbound domain (https://postilon.com/docs/inbound).
type Inbound struct{ c *Client }

// List returns received email, newest first. params may be nil.
func (r *Inbound) List(ctx context.Context, params *ListInboundParams) (*List[InboundEmail], error) {
	var q url.Values
	if params != nil {
		q = pageQuery(url.Values{}, params.Limit, params.Offset)
		if params.Q != "" {
			q.Set("q", params.Q)
		}
	}
	return do[List[InboundEmail]](ctx, r.c, http.MethodGet, "/v1/inbound", q, nil)
}

// Get returns a received email with its headers.
func (r *Inbound) Get(ctx context.Context, inboundID string) (*InboundEmail, error) {
	return do[InboundEmail](ctx, r.c, http.MethodGet, "/v1/inbound/"+pathID(inboundID), nil, nil)
}

// Attachment downloads attachment index (from 0, as in InboundEmail.Attachments).
func (r *Inbound) Attachment(ctx context.Context, inboundID string, index int) ([]byte, error) {
	return r.c.request(ctx, http.MethodGet, "/v1/inbound/"+pathID(inboundID)+"/attachments/"+strconv.Itoa(index), nil, nil, "", nil)
}

// Raw downloads the message as received (RFC 5322), for net/mail.ReadMessage.
func (r *Inbound) Raw(ctx context.Context, inboundID string) ([]byte, error) {
	return r.c.request(ctx, http.MethodGet, "/v1/inbound/"+pathID(inboundID)+"/raw", nil, nil, "", nil)
}
