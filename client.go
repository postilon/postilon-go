// Package postilon is a client for the Postilon email API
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
	"cmp"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	// Version is the version of this package.
	Version = "1.26.0"
	// DefaultBaseURL is the address of the Postilon API.
	DefaultBaseURL = "https://api.postilon.com"

	userAgent = "postilon-go/" + Version
)

// Client is a Postilon API client. It is safe for concurrent use.
type Client struct {
	Emails          *Emails
	Domains         *Domains
	Templates       *Templates
	Files           *Files
	Suppressions    *Suppressions
	Streams         *Streams
	Webhooks        *Webhooks
	Inbound         *Inbound
	ForwardingRules *ForwardingRules
	Inboxes         *Inboxes

	Contacts          *Contacts
	ContactProperties *ContactProperties
	Segments          *Segments
	Topics            *Topics
	Forms             *Forms
	Broadcasts        *Broadcasts
	Automations       *Automations
	Events            *Events
	Marketing         *Marketing
	Analytics         *Analytics

	APIKeys    *APIKeys
	Credits    *Credits
	Workspaces *Workspaces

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
	c.ForwardingRules = &ForwardingRules{c}
	c.Inboxes = &Inboxes{c}
	c.Contacts = &Contacts{c}
	c.ContactProperties = &ContactProperties{c}
	c.Segments = &Segments{c}
	c.Topics = &Topics{c}
	c.Forms = &Forms{c}
	c.Broadcasts = &Broadcasts{c}
	c.Automations = &Automations{c}
	c.Events = &Events{c}
	c.Marketing = &Marketing{c}
	c.Analytics = &Analytics{c}
	c.APIKeys = &APIKeys{c}
	c.Credits = &Credits{c}
	c.Workspaces = &Workspaces{c}
	return c
}

// request sends one API request. A non-nil body is sent as JSON. A successful response is
// decoded into out when out is not nil, and its body is returned as well.
func (c *Client) request(ctx context.Context, method, path string, query url.Values, body any, idempotencyKey string, out any) ([]byte, error) {
	return c.requestWithHeaders(ctx, method, path, query, body, map[string]string{"Idempotency-Key": idempotencyKey}, out)
}

func (c *Client) requestWithHeaders(ctx context.Context, method, path string, query url.Values, body any, headers map[string]string, out any) ([]byte, error) {
	var reader io.Reader
	contentType := ""
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader, contentType = bytes.NewReader(data), "application/json"
	}
	return c.send(ctx, method, path, query, reader, contentType, headers, out)
}

// send sends one API request with a body of contentType (none when reader is nil) and the headers
// that are not empty, and decodes a successful response into out as request does.
func (c *Client) send(ctx context.Context, method, path string, query url.Values, reader io.Reader, contentType string, headers map[string]string, out any) ([]byte, error) {
	if c.apiKey == "" {
		return nil, ErrMissingAPIKey
	}
	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, u, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for name, value := range headers {
		if value != "" {
			req.Header.Set(name, value)
		}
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

// SendBatch sends up to 1,000 emails (POST /v1/emails/batch). One email that cannot be sent refuses the
// whole batch, unless options ask for BatchValidationPermissive.
func (r *Emails) SendBatch(ctx context.Context, params *SendBatchParams, options ...SendBatchOptions) (*SendBatchResponse, error) {
	return r.sendBatch(ctx, params, options)
}

func (r *Emails) sendBatch(ctx context.Context, body any, options []SendBatchOptions) (*SendBatchResponse, error) {
	headers := map[string]string{}
	for _, o := range options {
		headers["Idempotency-Key"], headers["X-Batch-Validation"] = o.IdempotencyKey, string(o.Validation)
	}
	out := new(SendBatchResponse)
	if _, err := r.c.requestWithHeaders(ctx, http.MethodPost, "/v1/emails/batch", nil, body, headers, out); err != nil {
		return nil, err
	}
	return out, nil
}

// SendBatchEmails sends up to 1,000 whole emails, each with its own sender, recipients, content and
// send time (POST /v1/emails/batch with a list, as Resend's batch send). The emails cannot have
// Attachments, and their IdempotencyKey is not used: give one for the batch in options, as for SendBatch.
func (r *Emails) SendBatchEmails(ctx context.Context, emails []SendEmailParams, options ...SendBatchOptions) (*SendBatchResponse, error) {
	return r.sendBatch(ctx, emails, options)
}

// Get returns an email with its events.
func (r *Emails) Get(ctx context.Context, emailID string) (*Email, error) {
	return do[Email](ctx, r.c, http.MethodGet, "/v1/emails/"+pathID(emailID), nil, nil)
}

// List returns emails, newest first. params may be nil.
func (r *Emails) List(ctx context.Context, params *ListEmailsParams) (*List[Email], error) {
	return do[List[Email]](ctx, r.c, http.MethodGet, "/v1/emails", emailQuery(params), nil)
}

// ListEvents returns the events of all emails, oldest first, for copying them into a warehouse. Each
// call goes on from the last one's NextCursor. An event is listed about a minute after it was
// recorded. params may be nil.
func (r *Emails) ListEvents(ctx context.Context, params *ListEmailEventsParams) (*EmailEventPage, error) {
	q := url.Values{}
	if params != nil {
		q = pageQuery(q, params.Limit, 0)
		for name, v := range map[string]string{"after": params.After, "type": strings.Join(params.Types, ","), "since": params.Since} {
			if v != "" {
				q.Set(name, v)
			}
		}
	}
	return do[EmailEventPage](ctx, r.c, http.MethodGet, "/v1/emails/events", q, nil)
}

func emailQuery(params *ListEmailsParams) url.Values {
	if params == nil {
		return nil
	}
	q := pageQuery(url.Values{}, params.Limit, params.Offset)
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
	for name, v := range map[string]string{"from": params.From, "to": params.To, "tz": params.TZ} {
		if v != "" {
			q.Set(name, v)
		}
	}
	if params.Stream != "" {
		q.Set("stream", params.Stream)
	}
	if params.APIKeyID != "" {
		q.Set("api_key_id", params.APIKeyID)
	}
	if params.Tag != "" {
		q.Set("tag", params.Tag)
	}
	if params.TemplateID != "" {
		q.Set("template_id", params.TemplateID)
	}
	if params.Recipient != "" {
		q.Set("recipient", params.Recipient)
	}
	return q
}

// Update reschedules a scheduled email to params.ScheduledAt, which must be in the future (400
// invalid_scheduled_at), and adds an email.rescheduled event. An email that is no longer
// scheduled fails with 409 cannot_reschedule.
func (r *Emails) Update(ctx context.Context, emailID string, params *UpdateEmailParams) (*Email, error) {
	return do[Email](ctx, r.c, http.MethodPatch, "/v1/emails/"+pathID(emailID), nil, params)
}

// Cancel cancels a queued or scheduled email. Once delivery started it fails with
// 409 cannot_cancel.
func (r *Emails) Cancel(ctx context.Context, emailID string) (*Email, error) {
	return do[Email](ctx, r.c, http.MethodPost, "/v1/emails/"+pathID(emailID)+"/cancel", nil, nil)
}

// Resend sends an email again, as a new email with the same content, to the same people or to those in
// params.To (POST /v1/emails/{id}/resend). It is for email sent through the API or SMTP whose content is
// still stored, and fails with 409 cannot_resend while the email waits to be sent. params may be nil;
// set its IdempotencyKey so a retry never sends twice.
func (r *Emails) Resend(ctx context.Context, emailID string, params *ResendEmailParams) (*SendEmailResponse, error) {
	if params == nil {
		params = &ResendEmailParams{}
	}
	out := new(SendEmailResponse)
	if _, err := r.c.request(ctx, http.MethodPost, "/v1/emails/"+pathID(emailID)+"/resend", nil, params, params.IdempotencyKey, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Check looks for problems in an email without sending it, and opens its links. At most 20 a minute.
func (r *Emails) Check(ctx context.Context, params *CheckEmailParams) (*EmailCheck, error) {
	return do[EmailCheck](ctx, r.c, http.MethodPost, "/v1/emails/check", nil, params)
}

// Validate tells whether mail to an address is likely to arrive, without sending any. It costs 40
// credits per address, for workspaces with a paid plan; at most 10 a second.
func (r *Emails) Validate(ctx context.Context, email string) (*EmailValidation, error) {
	return do[EmailValidation](ctx, r.c, http.MethodPost, "/v1/emails/validate", nil, map[string]string{"email": email})
}

// ValidateBatch is Validate for 1 to 100 addresses at once, about 10 a second. Credits for all are
// needed at the start; an address listed twice costs once, and one without an answer nothing.
func (r *Emails) ValidateBatch(ctx context.Context, emails []string) (*EmailValidationList, error) {
	return do[EmailValidationList](ctx, r.c, http.MethodPost, "/v1/emails/validate/batch", nil, map[string][]string{"emails": emails})
}

// Share makes a link that shows the email to anyone who has it, for 48 hours. It cannot be taken
// back, so do not share an email with a password reset link or a code in it.
func (r *Emails) Share(ctx context.Context, emailID string) (*SharedEmail, error) {
	return do[SharedEmail](ctx, r.c, http.MethodPost, "/v1/emails/"+pathID(emailID)+"/share", nil, nil)
}

// ExportCSV downloads the workspace's emails as CSV, newest first (GET /v1/emails/export.csv), for
// encoding/csv: all of them, or those that match filters, whose Limit and Offset do not count.
func (r *Emails) ExportCSV(ctx context.Context, filters ...*ListEmailsParams) ([]byte, error) {
	var q url.Values
	if len(filters) > 0 && filters[0] != nil {
		f := *filters[0]
		f.Limit, f.Offset = 0, 0
		q = emailQuery(&f)
	}
	return r.c.request(ctx, http.MethodGet, "/v1/emails/export.csv", q, nil, "", nil)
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

// ConnectLink returns a link at which the owner of the domain approves adding its missing DNS
// records, when its DNS is at Cloudflare; Supported is false otherwise.
func (r *Domains) ConnectLink(ctx context.Context, domainID string) (*DomainConnectLink, error) {
	return do[DomainConnectLink](ctx, r.c, http.MethodGet, "/v1/domains/"+pathID(domainID)+"/connect-link", nil, nil)
}

// ZoneFile returns the records DNS does not have yet as a zone file (BIND's format), to import at a
// DNS provider.
func (r *Domains) ZoneFile(ctx context.Context, domainID string) ([]byte, error) {
	return r.c.request(ctx, http.MethodGet, "/v1/domains/"+pathID(domainID)+"/zone-file", nil, nil, "", nil)
}

// DMARCReport returns what mail providers reported about the mail sent in the domain's name, by
// sender, and its DMARC record. params may be nil.
func (r *Domains) DMARCReport(ctx context.Context, domainID string, params *DMARCReportParams) (*DMARCReport, error) {
	var q url.Values
	if params != nil && params.Days != 0 {
		q = url.Values{"days": {strconv.Itoa(params.Days)}}
	}
	return do[DMARCReport](ctx, r.c, http.MethodGet, "/v1/domains/"+pathID(domainID)+"/dmarc", q, nil)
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

// GetTracking returns the domain's custom tracking subdomain; its Hostname is empty when the
// domain has none.
func (r *Domains) GetTracking(ctx context.Context, domainID string) (*TrackingDomain, error) {
	return do[TrackingDomain](ctx, r.c, http.MethodGet, "/v1/domains/"+pathID(domainID)+"/tracking", nil, nil)
}

// SetTracking sets the domain's tracking subdomain, such as links for links.acme.com. Add the
// CNAME in the response's Record at your DNS provider.
func (r *Domains) SetTracking(ctx context.Context, domainID string, params *SetTrackingDomainParams) (*TrackingDomain, error) {
	return do[TrackingDomain](ctx, r.c, http.MethodPut, "/v1/domains/"+pathID(domainID)+"/tracking", nil, params)
}

// VerifyTracking checks the tracking subdomain again now.
func (r *Domains) VerifyTracking(ctx context.Context, domainID string) (*TrackingDomain, error) {
	return do[TrackingDomain](ctx, r.c, http.MethodPost, "/v1/domains/"+pathID(domainID)+"/tracking/verify", nil, nil)
}

// DeleteTracking removes the tracking subdomain; new emails use track.postilon.com again.
func (r *Domains) DeleteTracking(ctx context.Context, domainID string) error {
	_, err := r.c.request(ctx, http.MethodDelete, "/v1/domains/"+pathID(domainID)+"/tracking", nil, nil, "", nil)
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

// Update changes a template's draft.
func (r *Templates) Update(ctx context.Context, templateID string, params *UpdateTemplateParams) (*Template, error) {
	return do[Template](ctx, r.c, http.MethodPatch, "/v1/templates/"+pathID(templateID), nil, params)
}

// Publish publishes a template's draft: emails sent from then on use it.
func (r *Templates) Publish(ctx context.Context, templateID string) (*Template, error) {
	return do[Template](ctx, r.c, http.MethodPost, "/v1/templates/"+pathID(templateID)+"/publish", nil, nil)
}

// Duplicate copies a template's draft into a new draft template named "<name> (copy)".
func (r *Templates) Duplicate(ctx context.Context, templateID string) (*Template, error) {
	return do[Template](ctx, r.c, http.MethodPost, "/v1/templates/"+pathID(templateID)+"/duplicate", nil, nil)
}

// ListVersions returns the versions a template was published in, newest first, without their
// content; the newest 50 are kept. params may be nil.
func (r *Templates) ListVersions(ctx context.Context, templateID string, params *ListParams) (*List[TemplateVersion], error) {
	return do[List[TemplateVersion]](ctx, r.c, http.MethodGet, "/v1/templates/"+pathID(templateID)+"/versions", listQuery(params), nil)
}

// GetVersion returns one published version of a template with its content.
func (r *Templates) GetVersion(ctx context.Context, templateID string, version int) (*TemplateVersion, error) {
	return do[TemplateVersion](ctx, r.c, http.MethodGet, "/v1/templates/"+pathID(templateID)+"/versions/"+strconv.Itoa(version), nil, nil)
}

// RestoreVersion copies a version into the template's draft, replacing it; emails use it once the
// draft is published.
func (r *Templates) RestoreVersion(ctx context.Context, templateID string, version int) (*Template, error) {
	return do[Template](ctx, r.c, http.MethodPost, "/v1/templates/"+pathID(templateID)+"/versions/"+strconv.Itoa(version)+"/restore", nil, nil)
}

// CreateEditorSession lets one of your own customers edit this template inside your product: show the
// answer's URL in an iframe. Call it from your server, for the person who is signed in there.
func (r *Templates) CreateEditorSession(ctx context.Context, templateID string, params *CreateEditorSessionParams) (*EditorSession, error) {
	return do[EditorSession](ctx, r.c, http.MethodPost, "/v1/templates/"+pathID(templateID)+"/editor-sessions", nil, params)
}

// DeleteEditorSession ends an editor session at once.
func (r *Templates) DeleteEditorSession(ctx context.Context, templateID, sessionID string) error {
	_, err := r.c.request(ctx, http.MethodDelete, "/v1/templates/"+pathID(templateID)+"/editor-sessions/"+pathID(sessionID), nil, nil, "", nil)
	return err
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

// Search returns the suppressed addresses that contain a text. params may be nil.
func (r *Suppressions) Search(ctx context.Context, text string, params *ListParams) (*List[Suppression], error) {
	q := listQuery(params)
	if q == nil {
		q = url.Values{}
	}
	q.Set("q", text)
	return do[List[Suppression]](ctx, r.c, http.MethodGet, "/v1/suppressions", q, nil)
}

// Import adds the addresses of a CSV file, all or nothing (POST /v1/suppressions/import). Those already
// on the list stay as they are, and no suppression.added events are sent.
func (r *Suppressions) Import(ctx context.Context, params *ImportSuppressionsParams) (*SuppressionImport, error) {
	out := new(SuppressionImport)
	fields := map[string]string{"reason": params.Reason, "stream": params.Stream}
	if err := r.c.importCSV(ctx, "/v1/suppressions/import", cmp.Or(params.Filename, "suppressions.csv"), params.Content, fields, out); err != nil {
		return nil, err
	}
	return out, nil
}

// ExportCSV downloads every suppression as CSV, oldest first, with the columns an import reads
// (GET /v1/suppressions/export.csv).
func (r *Suppressions) ExportCSV(ctx context.Context) ([]byte, error) {
	return r.c.request(ctx, http.MethodGet, "/v1/suppressions/export.csv", nil, nil, "", nil)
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

// RotateSecret gives the endpoint a new SigningSecret. The old one signs too for params.KeepOldHours, so
// you can put the new one in place without refusing a request. params may be nil.
func (r *Webhooks) RotateSecret(ctx context.Context, webhookID string, params *RotateWebhookSecretParams) (*Webhook, error) {
	if params == nil {
		params = &RotateWebhookSecretParams{}
	}
	return do[Webhook](ctx, r.c, http.MethodPost, "/v1/webhooks/"+pathID(webhookID)+"/rotate-secret", nil, params)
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
		if params.Status != "" {
			q.Set("status", params.Status)
		}
	}
	return do[List[WebhookDelivery]](ctx, r.c, http.MethodGet, "/v1/webhooks/deliveries", q, nil)
}

// ReplayFailed queues the endpoint's failed deliveries again, the oldest first and at most 10,000 in one
// call, and returns how many. Test events stay failed.
func (r *Webhooks) ReplayFailed(ctx context.Context, webhookID string) (int, error) {
	out, err := do[struct {
		Queued int `json:"queued"`
	}](ctx, r.c, http.MethodPost, "/v1/webhooks/"+pathID(webhookID)+"/replay-failed", nil, nil)
	if err != nil {
		return 0, err
	}
	return out.Queued, nil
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

// Forward sends the email on to other addresses, with its attachments; answers go to its sender.
// It needs a live key. Set params.IdempotencyKey so a retry never sends twice.
func (r *Inbound) Forward(ctx context.Context, inboundID string, params *ForwardInboundParams) (*SendEmailResponse, error) {
	out := new(SendEmailResponse)
	if _, err := r.c.request(ctx, http.MethodPost, "/v1/inbound/"+pathID(inboundID)+"/forward", nil, params, params.IdempotencyKey, out); err != nil {
		return nil, err
	}
	return out, nil
}

// ForwardingRules manages the rules that forward received email
// (https://postilon.com/docs/inbound#forwarding). Changing them needs a live key.
type ForwardingRules struct{ c *Client }

// Create creates a rule for an address on an inbound domain, or for all of the domain's.
func (r *ForwardingRules) Create(ctx context.Context, params *CreateForwardingRuleParams) (*ForwardingRule, error) {
	return do[ForwardingRule](ctx, r.c, http.MethodPost, "/v1/forwarding-rules", nil, params)
}

// List returns every rule.
func (r *ForwardingRules) List(ctx context.Context) (*List[ForwardingRule], error) {
	return do[List[ForwardingRule]](ctx, r.c, http.MethodGet, "/v1/forwarding-rules", nil, nil)
}

// Get returns a rule.
func (r *ForwardingRules) Get(ctx context.Context, ruleID string) (*ForwardingRule, error) {
	return do[ForwardingRule](ctx, r.c, http.MethodGet, "/v1/forwarding-rules/"+pathID(ruleID), nil, nil)
}

// Update changes a rule's conditions or where it forwards to, or turns it on or off.
func (r *ForwardingRules) Update(ctx context.Context, ruleID string, params *UpdateForwardingRuleParams) (*ForwardingRule, error) {
	return do[ForwardingRule](ctx, r.c, http.MethodPatch, "/v1/forwarding-rules/"+pathID(ruleID), nil, params)
}

// Delete deletes a rule.
func (r *ForwardingRules) Delete(ctx context.Context, ruleID string) error {
	_, err := r.c.request(ctx, http.MethodDelete, "/v1/forwarding-rules/"+pathID(ruleID), nil, nil, "", nil)
	return err
}

// Inboxes keeps the mail to an address in threads to read, label and answer
// (https://postilon.com/docs/inboxes). inboxID is the inbox's ID (ibx_…) or its address.
type Inboxes struct{ c *Client }

func inboxPath(inboxID string) string { return "/v1/inboxes/" + pathID(inboxID) }

func threadPath(inboxID, threadID string) string {
	return inboxPath(inboxID) + "/threads/" + pathID(threadID)
}

// Create creates an inbox on an inbound domain. A workspace can have 3.
func (r *Inboxes) Create(ctx context.Context, params *CreateInboxParams) (*Inbox, error) {
	return do[Inbox](ctx, r.c, http.MethodPost, "/v1/inboxes", nil, params)
}

// List returns the inboxes, newest first.
func (r *Inboxes) List(ctx context.Context) (*List[Inbox], error) {
	return do[List[Inbox]](ctx, r.c, http.MethodGet, "/v1/inboxes", nil, nil)
}

// Get returns an inbox.
func (r *Inboxes) Get(ctx context.Context, inboxID string) (*Inbox, error) {
	return do[Inbox](ctx, r.c, http.MethodGet, inboxPath(inboxID), nil, nil)
}

// Update changes an inbox's name or from name.
func (r *Inboxes) Update(ctx context.Context, inboxID string, params *UpdateInboxParams) (*Inbox, error) {
	return do[Inbox](ctx, r.c, http.MethodPatch, inboxPath(inboxID), nil, params)
}

// Delete deletes an inbox with its threads and labels; its messages stay under Receiving and Emails.
func (r *Inboxes) Delete(ctx context.Context, inboxID string) error {
	_, err := r.c.request(ctx, http.MethodDelete, inboxPath(inboxID), nil, nil, "", nil)
	return err
}

// SendEmail sends a new email from the inbox, starting a thread. It needs a live key. Set
// params.IdempotencyKey so a retry never sends twice.
func (r *Inboxes) SendEmail(ctx context.Context, inboxID string, params *SendInboxEmailParams) (*InboxEmailResponse, error) {
	out := new(InboxEmailResponse)
	if _, err := r.c.request(ctx, http.MethodPost, inboxPath(inboxID)+"/emails", nil, params, params.IdempotencyKey, out); err != nil {
		return nil, err
	}
	return out, nil
}

func threadQuery(p *ListThreadsParams) url.Values {
	q := url.Values{}
	if p == nil {
		return q
	}
	pageQuery(q, p.Limit, p.Offset)
	if len(p.Folders) > 0 {
		q.Set("folders", strings.Join(p.Folders, ","))
	}
	if len(p.Labels) > 0 {
		q.Set("labels", strings.Join(p.Labels, ","))
	}
	if p.Read != nil {
		q.Set("read", strconv.FormatBool(*p.Read))
	}
	if p.Assignee != "" {
		q.Set("assignee", p.Assignee)
	}
	if p.Q != "" {
		q.Set("q", p.Q)
	}
	return q
}

// ListThreads returns threads, most recently active first; without Folders, those in inbox.
// params may be nil.
func (r *Inboxes) ListThreads(ctx context.Context, inboxID string, params *ListThreadsParams) (*List[InboxThread], error) {
	return do[List[InboxThread]](ctx, r.c, http.MethodGet, inboxPath(inboxID)+"/threads", threadQuery(params), nil)
}

// SearchThreads returns the threads whose subject, addresses or text match query, with the
// filters of params, which may be nil.
func (r *Inboxes) SearchThreads(ctx context.Context, inboxID, query string, params *ListThreadsParams) (*List[InboxThread], error) {
	q := threadQuery(params)
	q.Set("query", query)
	return do[List[InboxThread]](ctx, r.c, http.MethodGet, inboxPath(inboxID)+"/threads/search", q, nil)
}

// GetThread returns a thread.
func (r *Inboxes) GetThread(ctx context.Context, inboxID, threadID string) (*InboxThread, error) {
	return do[InboxThread](ctx, r.c, http.MethodGet, threadPath(inboxID, threadID), nil, nil)
}

// UpdateThread marks a thread read or unread, moves it to another folder, or assigns it to a member.
func (r *Inboxes) UpdateThread(ctx context.Context, inboxID, threadID string, params *UpdateThreadParams) (*InboxThread, error) {
	return do[InboxThread](ctx, r.c, http.MethodPatch, threadPath(inboxID, threadID), nil, params)
}

// DeleteThread moves a thread to the trash, where it is deleted for good 30 days later.
func (r *Inboxes) DeleteThread(ctx context.Context, inboxID, threadID string) error {
	_, err := r.c.request(ctx, http.MethodDelete, threadPath(inboxID, threadID), nil, nil, "", nil)
	return err
}

// ListThreadEmails returns a thread's messages with their content, oldest first.
func (r *Inboxes) ListThreadEmails(ctx context.Context, inboxID, threadID string) (*List[InboxMessage], error) {
	return do[List[InboxMessage]](ctx, r.c, http.MethodGet, threadPath(inboxID, threadID)+"/emails", nil, nil)
}

// GetThreadEmail returns one message of a thread: inb_… for a received one, msg_… for a sent one.
func (r *Inboxes) GetThreadEmail(ctx context.Context, inboxID, threadID, emailID string) (*InboxMessage, error) {
	return do[InboxMessage](ctx, r.c, http.MethodGet, threadPath(inboxID, threadID)+"/emails/"+pathID(emailID), nil, nil)
}

// Reply answers a message of a thread from the inbox, in the same thread. It needs a live key.
// Set params.IdempotencyKey so a retry never sends twice.
func (r *Inboxes) Reply(ctx context.Context, inboxID, threadID, emailID string, params *ReplyParams) (*InboxEmailResponse, error) {
	out := new(InboxEmailResponse)
	path := threadPath(inboxID, threadID) + "/emails/" + pathID(emailID) + "/reply"
	if _, err := r.c.request(ctx, http.MethodPost, path, nil, params, params.IdempotencyKey, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Forward sends a message of a thread on to others, under a note, with its attachments. The email
// joins the thread. It needs a live key. Set params.IdempotencyKey so a retry never sends twice.
func (r *Inboxes) Forward(ctx context.Context, inboxID, threadID, emailID string, params *ForwardParams) (*InboxEmailResponse, error) {
	out := new(InboxEmailResponse)
	path := threadPath(inboxID, threadID) + "/emails/" + pathID(emailID) + "/forward"
	if _, err := r.c.request(ctx, http.MethodPost, path, nil, params, params.IdempotencyKey, out); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateDraft saves an email or a reply to send later. A message has one draft at a time: asking for
// a second returns the first, unchanged.
func (r *Inboxes) CreateDraft(ctx context.Context, inboxID string, params *CreateDraftParams) (*InboxDraft, error) {
	return do[InboxDraft](ctx, r.c, http.MethodPost, inboxPath(inboxID)+"/drafts", nil, params)
}

// ListDrafts returns the inbox's drafts, last changed first. params may be nil.
func (r *Inboxes) ListDrafts(ctx context.Context, inboxID string, params *ListDraftsParams) (*List[InboxDraft], error) {
	q := url.Values{}
	if params != nil {
		pageQuery(q, params.Limit, params.Offset)
		if params.ThreadID != "" {
			q.Set("thread_id", params.ThreadID)
		}
	}
	return do[List[InboxDraft]](ctx, r.c, http.MethodGet, inboxPath(inboxID)+"/drafts", q, nil)
}

// GetDraft returns a draft.
func (r *Inboxes) GetDraft(ctx context.Context, inboxID, draftID string) (*InboxDraft, error) {
	return do[InboxDraft](ctx, r.c, http.MethodGet, inboxPath(inboxID)+"/drafts/"+pathID(draftID), nil, nil)
}

// UpdateDraft changes a draft.
func (r *Inboxes) UpdateDraft(ctx context.Context, inboxID, draftID string, params *UpdateDraftParams) (*InboxDraft, error) {
	return do[InboxDraft](ctx, r.c, http.MethodPatch, inboxPath(inboxID)+"/drafts/"+pathID(draftID), nil, params)
}

// DeleteDraft discards a draft.
func (r *Inboxes) DeleteDraft(ctx context.Context, inboxID, draftID string) error {
	_, err := r.c.request(ctx, http.MethodDelete, inboxPath(inboxID)+"/drafts/"+pathID(draftID), nil, nil, "", nil)
	return err
}

// SendDraft sends a draft, which is then gone. It needs a live key. A draft is sent once: sending it
// again returns the same email.
func (r *Inboxes) SendDraft(ctx context.Context, inboxID, draftID string) (*InboxEmailResponse, error) {
	return do[InboxEmailResponse](ctx, r.c, http.MethodPost, inboxPath(inboxID)+"/drafts/"+pathID(draftID)+"/send", nil, nil)
}

// SendDraftIfUnchanged is SendDraft for a draft as it was at updatedAt, its UpdatedAt when you last read
// it: when it was changed after that, it is not sent and the error's code is draft_changed.
func (r *Inboxes) SendDraftIfUnchanged(ctx context.Context, inboxID, draftID string, updatedAt time.Time) (*InboxEmailResponse, error) {
	body := map[string]time.Time{"expected_updated_at": updatedAt}
	return do[InboxEmailResponse](ctx, r.c, http.MethodPost, inboxPath(inboxID)+"/drafts/"+pathID(draftID)+"/send", nil, body)
}

// AddDraftAttachment attaches a file, up to 20 to a draft, and returns the draft.
func (r *Inboxes) AddDraftAttachment(ctx context.Context, inboxID, draftID string, params *AddDraftAttachmentParams) (*InboxDraft, error) {
	return do[InboxDraft](ctx, r.c, http.MethodPost, inboxPath(inboxID)+"/drafts/"+pathID(draftID)+"/attachments", nil, params)
}

// DeleteDraftAttachment removes a file (att_…) from a draft and returns the draft.
func (r *Inboxes) DeleteDraftAttachment(ctx context.Context, inboxID, draftID, attachmentID string) (*InboxDraft, error) {
	return do[InboxDraft](ctx, r.c, http.MethodDelete, inboxPath(inboxID)+"/drafts/"+pathID(draftID)+"/attachments/"+pathID(attachmentID), nil, nil)
}

// AddThreadLabels adds labels (lbl_…) to a thread and returns its labels.
func (r *Inboxes) AddThreadLabels(ctx context.Context, inboxID, threadID string, labelIDs []string) (*List[InboxLabel], error) {
	body := map[string][]string{"labels": labelIDs}
	return do[List[InboxLabel]](ctx, r.c, http.MethodPost, threadPath(inboxID, threadID)+"/labels", nil, body)
}

// SetThreadLabels replaces a thread's labels; no IDs clears them.
func (r *Inboxes) SetThreadLabels(ctx context.Context, inboxID, threadID string, labelIDs []string) (*List[InboxLabel], error) {
	if labelIDs == nil {
		labelIDs = []string{}
	}
	body := map[string][]string{"labels": labelIDs}
	return do[List[InboxLabel]](ctx, r.c, http.MethodPut, threadPath(inboxID, threadID)+"/labels", nil, body)
}

// RemoveThreadLabel takes a label off a thread and returns the labels left.
func (r *Inboxes) RemoveThreadLabel(ctx context.Context, inboxID, threadID, labelID string) (*List[InboxLabel], error) {
	return do[List[InboxLabel]](ctx, r.c, http.MethodDelete, threadPath(inboxID, threadID)+"/labels/"+pathID(labelID), nil, nil)
}

// CreateLabel creates a label in the inbox. An inbox has up to 100.
func (r *Inboxes) CreateLabel(ctx context.Context, inboxID string, params *CreateLabelParams) (*InboxLabel, error) {
	return do[InboxLabel](ctx, r.c, http.MethodPost, inboxPath(inboxID)+"/labels", nil, params)
}

// ListLabels returns the inbox's labels, oldest first.
func (r *Inboxes) ListLabels(ctx context.Context, inboxID string) (*List[InboxLabel], error) {
	return do[List[InboxLabel]](ctx, r.c, http.MethodGet, inboxPath(inboxID)+"/labels", nil, nil)
}

// UpdateLabel renames or recolors a label.
func (r *Inboxes) UpdateLabel(ctx context.Context, inboxID, labelID string, params *UpdateLabelParams) (*InboxLabel, error) {
	return do[InboxLabel](ctx, r.c, http.MethodPatch, inboxPath(inboxID)+"/labels/"+pathID(labelID), nil, params)
}

// DeleteLabel deletes a label; it leaves every thread.
func (r *Inboxes) DeleteLabel(ctx context.Context, inboxID, labelID string) error {
	_, err := r.c.request(ctx, http.MethodDelete, inboxPath(inboxID)+"/labels/"+pathID(labelID), nil, nil, "", nil)
	return err
}

// Contacts manages the Audience's contacts (https://postilon.com/docs/audience). A contact is
// named by its ID or its email address.
type Contacts struct{ c *Client }

func contactPath(contact string) string { return "/v1/contacts/" + pathID(contact) }

// Create creates a contact. An address in use fails with 409 already_exists.
func (r *Contacts) Create(ctx context.Context, params *CreateContactParams) (*Contact, error) {
	return do[Contact](ctx, r.c, http.MethodPost, "/v1/contacts", nil, params)
}

// List returns contacts, newest first. params may be nil.
func (r *Contacts) List(ctx context.Context, params *ListContactsParams) (*List[Contact], error) {
	var q url.Values
	if params != nil {
		q = pageQuery(url.Values{}, params.Limit, params.Offset)
		if params.Q != "" {
			q.Set("q", params.Q)
		}
		if params.SegmentID != "" {
			q.Set("segment_id", params.SegmentID)
		}
	}
	return do[List[Contact]](ctx, r.c, http.MethodGet, "/v1/contacts", q, nil)
}

// ExportCSV downloads every contact as CSV, oldest first, with one column per property
// (GET /v1/contacts/export.csv), for encoding/csv.
func (r *Contacts) ExportCSV(ctx context.Context) ([]byte, error) {
	return r.c.request(ctx, http.MethodGet, "/v1/contacts/export.csv", nil, nil, "", nil)
}

// Get returns a contact by ID or email address.
func (r *Contacts) Get(ctx context.Context, contact string) (*Contact, error) {
	return do[Contact](ctx, r.c, http.MethodGet, contactPath(contact), nil, nil)
}

// Update changes the fields params sets; Properties are merged, and a nil value removes one.
func (r *Contacts) Update(ctx context.Context, contact string, params *UpdateContactParams) (*Contact, error) {
	return do[Contact](ctx, r.c, http.MethodPatch, contactPath(contact), nil, params)
}

// Delete deletes a contact.
func (r *Contacts) Delete(ctx context.Context, contact string) error {
	_, err := r.c.request(ctx, http.MethodDelete, contactPath(contact), nil, nil, "", nil)
	return err
}

// ListSegments returns the segments the contact is in.
func (r *Contacts) ListSegments(ctx context.Context, contact string) (*List[Segment], error) {
	return do[List[Segment]](ctx, r.c, http.MethodGet, contactPath(contact)+"/segments", nil, nil)
}

// AddToSegment adds the contact to a segment.
func (r *Contacts) AddToSegment(ctx context.Context, contact, segmentID string) error {
	_, err := r.c.request(ctx, http.MethodPost, contactPath(contact)+"/segments/"+pathID(segmentID), nil, nil, "", nil)
	return err
}

// RemoveFromSegment removes the contact from a segment.
func (r *Contacts) RemoveFromSegment(ctx context.Context, contact, segmentID string) error {
	_, err := r.c.request(ctx, http.MethodDelete, contactPath(contact)+"/segments/"+pathID(segmentID), nil, nil, "", nil)
	return err
}

// ListTopics returns the contact's subscription to every topic.
func (r *Contacts) ListTopics(ctx context.Context, contact string) (*List[ContactTopic], error) {
	return do[List[ContactTopic]](ctx, r.c, http.MethodGet, contactPath(contact)+"/topics", nil, nil)
}

// UpdateTopics changes the contact's subscriptions and returns them all.
func (r *Contacts) UpdateTopics(ctx context.Context, contact string, topics []TopicSubscription) (*List[ContactTopic], error) {
	body := map[string][]TopicSubscription{"topics": topics}
	return do[List[ContactTopic]](ctx, r.c, http.MethodPatch, contactPath(contact)+"/topics", nil, body)
}

// ListConsents returns the changes of the contact's subscriptions, newest first: when and how it
// opted in or out.
func (r *Contacts) ListConsents(ctx context.Context, contact string, params *ListParams) (*List[ContactConsent], error) {
	return do[List[ContactConsent]](ctx, r.c, http.MethodGet, contactPath(contact)+"/consents", listQuery(params), nil)
}

// Import imports contacts from a CSV file with a header row, all or nothing.
func (r *Contacts) Import(ctx context.Context, params *ImportContactsParams) (*ContactImport, error) {
	fields := map[string]string{"on_conflict": params.OnConflict}
	lists := map[string]any{}
	if params.ColumnMap != nil {
		lists["column_map"] = params.ColumnMap
	}
	if len(params.Segments) > 0 {
		lists["segments"] = params.Segments
	}
	if len(params.Topics) > 0 {
		lists["topics"] = params.Topics
	}
	for name, v := range lists {
		data, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		fields[name] = string(data)
	}
	out := new(ContactImport)
	if err := r.c.importCSV(ctx, "/v1/contacts/imports", cmp.Or(params.Filename, "contacts.csv"), params.Content, fields, out); err != nil {
		return nil, err
	}
	return out, nil
}

// importCSV posts a CSV file as multipart/form-data, with the fields that are not empty.
func (c *Client) importCSV(ctx context.Context, path, filename string, content []byte, fields map[string]string, out any) error {
	var buf bytes.Buffer
	form := multipart.NewWriter(&buf)
	part, err := form.CreateFormFile("file", filename)
	if err != nil {
		return err
	}
	if _, err := part.Write(content); err != nil {
		return err
	}
	for name, value := range fields {
		if value == "" {
			continue
		}
		if err := form.WriteField(name, value); err != nil {
			return err
		}
	}
	if err := form.Close(); err != nil {
		return err
	}
	_, err = c.send(ctx, http.MethodPost, path, nil, &buf, form.FormDataContentType(), nil, out)
	return err
}

// ListImports returns recent imports.
func (r *Contacts) ListImports(ctx context.Context) (*List[ContactImport], error) {
	return do[List[ContactImport]](ctx, r.c, http.MethodGet, "/v1/contacts/imports", nil, nil)
}

// GetImport returns an import.
func (r *Contacts) GetImport(ctx context.Context, importID string) (*ContactImport, error) {
	return do[ContactImport](ctx, r.c, http.MethodGet, "/v1/contacts/imports/"+pathID(importID), nil, nil)
}

// ContactProperties manages the properties contacts can carry, such as plan.
type ContactProperties struct{ c *Client }

// Create defines a property. A key in use fails with 409 already_exists.
func (r *ContactProperties) Create(ctx context.Context, params *CreateContactPropertyParams) (*ContactProperty, error) {
	return do[ContactProperty](ctx, r.c, http.MethodPost, "/v1/contact-properties", nil, params)
}

// List returns every property.
func (r *ContactProperties) List(ctx context.Context) (*List[ContactProperty], error) {
	return do[List[ContactProperty]](ctx, r.c, http.MethodGet, "/v1/contact-properties", nil, nil)
}

// Get returns a property.
func (r *ContactProperties) Get(ctx context.Context, propertyID string) (*ContactProperty, error) {
	return do[ContactProperty](ctx, r.c, http.MethodGet, "/v1/contact-properties/"+pathID(propertyID), nil, nil)
}

// Update changes a property's fallback value.
func (r *ContactProperties) Update(ctx context.Context, propertyID string, params *UpdateContactPropertyParams) (*ContactProperty, error) {
	return do[ContactProperty](ctx, r.c, http.MethodPatch, "/v1/contact-properties/"+pathID(propertyID), nil, params)
}

// Delete deletes a property and every contact's value of it.
func (r *ContactProperties) Delete(ctx context.Context, propertyID string) error {
	_, err := r.c.request(ctx, http.MethodDelete, "/v1/contact-properties/"+pathID(propertyID), nil, nil, "", nil)
	return err
}

// Segments manages the groups of contacts broadcasts go to.
type Segments struct{ c *Client }

// Create creates a segment.
func (r *Segments) Create(ctx context.Context, params *SegmentParams) (*Segment, error) {
	return do[Segment](ctx, r.c, http.MethodPost, "/v1/segments", nil, params)
}

// List returns every segment with its contact count.
func (r *Segments) List(ctx context.Context) (*List[Segment], error) {
	return do[List[Segment]](ctx, r.c, http.MethodGet, "/v1/segments", nil, nil)
}

// Get returns a segment.
func (r *Segments) Get(ctx context.Context, segmentID string) (*Segment, error) {
	return do[Segment](ctx, r.c, http.MethodGet, "/v1/segments/"+pathID(segmentID), nil, nil)
}

// Preview returns how many contacts meet conditions now, without creating a segment.
func (r *Segments) Preview(ctx context.Context, conditions *SegmentConditions) (int, error) {
	res, err := do[struct {
		ContactCount int `json:"contact_count"`
	}](ctx, r.c, http.MethodPost, "/v1/segments/preview", nil, map[string]any{"conditions": conditions})
	if err != nil {
		return 0, err
	}
	return res.ContactCount, nil
}

// Update renames a segment, or replaces a dynamic segment's conditions.
func (r *Segments) Update(ctx context.Context, segmentID string, params *SegmentParams) (*Segment, error) {
	return do[Segment](ctx, r.c, http.MethodPatch, "/v1/segments/"+pathID(segmentID), nil, params)
}

// Delete deletes a segment; its contacts stay.
func (r *Segments) Delete(ctx context.Context, segmentID string) error {
	_, err := r.c.request(ctx, http.MethodDelete, "/v1/segments/"+pathID(segmentID), nil, nil, "", nil)
	return err
}

// ListContacts returns a segment's contacts, newest first. params may be nil.
func (r *Segments) ListContacts(ctx context.Context, segmentID string, params *ListParams) (*List[Contact], error) {
	return do[List[Contact]](ctx, r.c, http.MethodGet, "/v1/segments/"+pathID(segmentID)+"/contacts", listQuery(params), nil)
}

// Topics manages the kinds of email contacts subscribe to or leave.
type Topics struct{ c *Client }

// Create creates a topic. Its DefaultSubscription cannot change later.
func (r *Topics) Create(ctx context.Context, params *CreateTopicParams) (*Topic, error) {
	return do[Topic](ctx, r.c, http.MethodPost, "/v1/topics", nil, params)
}

// List returns every topic.
func (r *Topics) List(ctx context.Context) (*List[Topic], error) {
	return do[List[Topic]](ctx, r.c, http.MethodGet, "/v1/topics", nil, nil)
}

// Get returns a topic.
func (r *Topics) Get(ctx context.Context, topicID string) (*Topic, error) {
	return do[Topic](ctx, r.c, http.MethodGet, "/v1/topics/"+pathID(topicID), nil, nil)
}

// Update changes a topic's name, description or visibility.
func (r *Topics) Update(ctx context.Context, topicID string, params *UpdateTopicParams) (*Topic, error) {
	return do[Topic](ctx, r.c, http.MethodPatch, "/v1/topics/"+pathID(topicID), nil, params)
}

// Delete deletes a topic.
func (r *Topics) Delete(ctx context.Context, topicID string) error {
	_, err := r.c.request(ctx, http.MethodDelete, "/v1/topics/"+pathID(topicID), nil, nil, "", nil)
	return err
}

// Forms manages signup forms that add people to the Audience (https://postilon.com/docs/forms).
type Forms struct{ c *Client }

// Create creates a form. Double opt-in is on unless params turns it off.
func (r *Forms) Create(ctx context.Context, params *FormParams) (*Form, error) {
	return do[Form](ctx, r.c, http.MethodPost, "/v1/forms", nil, params)
}

// List returns every form.
func (r *Forms) List(ctx context.Context) (*List[Form], error) {
	return do[List[Form]](ctx, r.c, http.MethodGet, "/v1/forms", nil, nil)
}

// Get returns a form.
func (r *Forms) Get(ctx context.Context, formID string) (*Form, error) {
	return do[Form](ctx, r.c, http.MethodGet, "/v1/forms/"+pathID(formID), nil, nil)
}

// Update changes the fields of params that are set.
func (r *Forms) Update(ctx context.Context, formID string, params *FormParams) (*Form, error) {
	return do[Form](ctx, r.c, http.MethodPatch, "/v1/forms/"+pathID(formID), nil, params)
}

// Delete deletes a form and its signups; the contacts stay.
func (r *Forms) Delete(ctx context.Context, formID string) error {
	_, err := r.c.request(ctx, http.MethodDelete, "/v1/forms/"+pathID(formID), nil, nil, "", nil)
	return err
}

// ListSubmissions returns who signed up, newest first: one entry per email address. params may be nil.
func (r *Forms) ListSubmissions(ctx context.Context, formID string, params *ListFormSubmissionsParams) (*List[FormSubmission], error) {
	q := url.Values{}
	if params != nil {
		q = listQuery(&ListParams{Limit: params.Limit, Offset: params.Offset})
		if params.Status != "" {
			q.Set("status", params.Status)
		}
	}
	return do[List[FormSubmission]](ctx, r.c, http.MethodGet, "/v1/forms/"+pathID(formID)+"/submissions", q, nil)
}

// Broadcasts sends marketing email to a segment (https://postilon.com/docs/broadcasts).
type Broadcasts struct{ c *Client }

func broadcastPath(broadcastID string) string { return "/v1/broadcasts/" + pathID(broadcastID) }

// Create saves a draft; with params.Send, it sends or schedules it too.
func (r *Broadcasts) Create(ctx context.Context, params *CreateBroadcastParams) (*Broadcast, error) {
	return do[Broadcast](ctx, r.c, http.MethodPost, "/v1/broadcasts", nil, params)
}

// List returns broadcasts without their content, newest first. params may be nil.
func (r *Broadcasts) List(ctx context.Context, params *ListParams) (*List[Broadcast], error) {
	return do[List[Broadcast]](ctx, r.c, http.MethodGet, "/v1/broadcasts", listQuery(params), nil)
}

// Get returns a broadcast, with Stats once sent.
func (r *Broadcasts) Get(ctx context.Context, broadcastID string) (*Broadcast, error) {
	return do[Broadcast](ctx, r.c, http.MethodGet, broadcastPath(broadcastID), nil, nil)
}

// Update changes a draft or scheduled broadcast.
func (r *Broadcasts) Update(ctx context.Context, broadcastID string, params *UpdateBroadcastParams) (*Broadcast, error) {
	return do[Broadcast](ctx, r.c, http.MethodPatch, broadcastPath(broadcastID), nil, params)
}

// Delete deletes a draft, scheduled or canceled broadcast.
func (r *Broadcasts) Delete(ctx context.Context, broadcastID string) error {
	_, err := r.c.request(ctx, http.MethodDelete, broadcastPath(broadcastID), nil, nil, "", nil)
	return err
}

// Send sends a broadcast now, or at params.ScheduledAt (up to 30 days ahead). params may be nil.
func (r *Broadcasts) Send(ctx context.Context, broadcastID string, params *SendBroadcastParams) (*Broadcast, error) {
	var body any
	if params != nil {
		body = params
	}
	return do[Broadcast](ctx, r.c, http.MethodPost, broadcastPath(broadcastID)+"/send", nil, body)
}

// Cancel stops a scheduled broadcast, or the emails of a sent one still waiting to go out.
func (r *Broadcasts) Cancel(ctx context.Context, broadcastID string) (*CancelBroadcastResponse, error) {
	return do[CancelBroadcastResponse](ctx, r.c, http.MethodPost, broadcastPath(broadcastID)+"/cancel", nil, nil)
}

// ChooseWinner ends an A/B test early: the version, a, b, c or d, goes to the rest of the segment now. The
// error is a 409 no_ab_test_waiting when no winner is waited for.
func (r *Broadcasts) ChooseWinner(ctx context.Context, broadcastID, winner string) (*Broadcast, error) {
	return do[Broadcast](ctx, r.c, http.MethodPost, broadcastPath(broadcastID)+"/winner", nil, map[string]string{"winner": winner})
}

// Duplicate copies a broadcast into a new draft.
func (r *Broadcasts) Duplicate(ctx context.Context, broadcastID string) (*Broadcast, error) {
	return do[Broadcast](ctx, r.c, http.MethodPost, broadcastPath(broadcastID)+"/duplicate", nil, nil)
}

// Test sends the broadcast as it stands to up to 5 addresses, with [Test] before the subject.
func (r *Broadcasts) Test(ctx context.Context, broadcastID string, params *TestBroadcastParams) (*TestBroadcastResponse, error) {
	return do[TestBroadcastResponse](ctx, r.c, http.MethodPost, broadcastPath(broadcastID)+"/test", nil, params)
}

// ListRecipients returns the broadcast's emails and their status. params may be nil.
func (r *Broadcasts) ListRecipients(ctx context.Context, broadcastID string, params *ListBroadcastRecipientsParams) (*List[BroadcastRecipient], error) {
	var q url.Values
	if params != nil {
		q = pageQuery(url.Values{}, params.Limit, params.Offset)
		if params.Status != "" {
			q.Set("status", params.Status)
		}
	}
	return do[List[BroadcastRecipient]](ctx, r.c, http.MethodGet, broadcastPath(broadcastID)+"/recipients", q, nil)
}

// ExportRecipientsCSV downloads every email of the broadcast as CSV, with when it was delivered, first
// opened and first clicked (GET /v1/broadcasts/{id}/recipients/export.csv), for encoding/csv.
func (r *Broadcasts) ExportRecipientsCSV(ctx context.Context, broadcastID string) ([]byte, error) {
	return r.c.request(ctx, http.MethodGet, broadcastPath(broadcastID)+"/recipients/export.csv", nil, nil, "", nil)
}

// Automations sends marketing email when something happens to a contact
// (https://postilon.com/docs/automations).
type Automations struct{ c *Client }

func automationPath(automationID string) string { return "/v1/automations/" + pathID(automationID) }

// Create saves a draft; with params.Status "active", it activates it too.
func (r *Automations) Create(ctx context.Context, params *CreateAutomationParams) (*Automation, error) {
	return do[Automation](ctx, r.c, http.MethodPost, "/v1/automations", nil, params)
}

// List returns automations without their step content, newest first. params may be nil.
func (r *Automations) List(ctx context.Context, params *ListAutomationsParams) (*List[Automation], error) {
	var q url.Values
	if params != nil {
		q = pageQuery(url.Values{}, params.Limit, params.Offset)
		if params.Status != "" {
			q.Set("status", params.Status)
		}
	}
	return do[List[Automation]](ctx, r.c, http.MethodGet, "/v1/automations", q, nil)
}

// Get returns an automation with the stats of its runs and emails.
func (r *Automations) Get(ctx context.Context, automationID string) (*Automation, error) {
	return do[Automation](ctx, r.c, http.MethodGet, automationPath(automationID), nil, nil)
}

// Update changes a draft or paused automation; of an active one, only the name.
func (r *Automations) Update(ctx context.Context, automationID string, params *UpdateAutomationParams) (*Automation, error) {
	return do[Automation](ctx, r.c, http.MethodPatch, automationPath(automationID), nil, params)
}

// Delete deletes an automation and its runs.
func (r *Automations) Delete(ctx context.Context, automationID string) error {
	_, err := r.c.request(ctx, http.MethodDelete, automationPath(automationID), nil, nil, "", nil)
	return err
}

// Duplicate copies an automation, without its runs, into a new draft named "<name> (copy)".
func (r *Automations) Duplicate(ctx context.Context, automationID string) (*Automation, error) {
	return do[Automation](ctx, r.c, http.MethodPost, automationPath(automationID)+"/duplicate", nil, nil)
}

// Activate checks an automation and turns it on.
func (r *Automations) Activate(ctx context.Context, automationID string) (*Automation, error) {
	return do[Automation](ctx, r.c, http.MethodPost, automationPath(automationID)+"/activate", nil, nil)
}

// Pause stops new runs; runs in progress wait at their step until it is active again.
func (r *Automations) Pause(ctx context.Context, automationID string) (*Automation, error) {
	return do[Automation](ctx, r.c, http.MethodPost, automationPath(automationID)+"/pause", nil, nil)
}

// TestStep sends a send_email step, in any branch, as it stands to up to 5 addresses, with
// [Test] before the subject.
func (r *Automations) TestStep(ctx context.Context, automationID, stepKey string, params *TestAutomationStepParams) (*TestBroadcastResponse, error) {
	return do[TestBroadcastResponse](ctx, r.c, http.MethodPost, automationPath(automationID)+"/steps/"+pathID(stepKey)+"/test", nil, params)
}

// ListRuns returns an automation's runs, newest first. params may be nil.
func (r *Automations) ListRuns(ctx context.Context, automationID string, params *ListAutomationRunsParams) (*List[AutomationRun], error) {
	var q url.Values
	if params != nil {
		q = pageQuery(url.Values{}, params.Limit, params.Offset)
		if len(params.Status) > 0 {
			q.Set("status", strings.Join(params.Status, ","))
		}
	}
	return do[List[AutomationRun]](ctx, r.c, http.MethodGet, automationPath(automationID)+"/runs", q, nil)
}

// GetRun returns one run, with the steps it went through.
func (r *Automations) GetRun(ctx context.Context, automationID, runID string) (*AutomationRun, error) {
	return do[AutomationRun](ctx, r.c, http.MethodGet, automationPath(automationID)+"/runs/"+pathID(runID), nil, nil)
}

// CancelRun cancels a running or quota_exceeded run.
func (r *Automations) CancelRun(ctx context.Context, automationID, runID string) (*AutomationRun, error) {
	return do[AutomationRun](ctx, r.c, http.MethodPost, automationPath(automationID)+"/runs/"+pathID(runID)+"/cancel", nil, nil)
}

// RetryRun retries a run without sending the event again; the automation must be active. A failed
// run is retried once, within 30 days, if it sent no email, as a new run from the trigger (with
// RetryOf); a quota_exceeded run goes on at once (402 card_required, or 429
// marketing_limit_reached while what held it is there). It returns the run that goes on, and can
// send real email.
func (r *Automations) RetryRun(ctx context.Context, automationID, runID string) (*AutomationRun, error) {
	return do[AutomationRun](ctx, r.c, http.MethodPost, automationPath(automationID)+"/runs/"+pathID(runID)+"/retry", nil, nil)
}

// Events sends and manages the custom events automations start on. An event is named by its ID
// or its name.
type Events struct{ c *Client }

// Send sends a custom event for a contact, starting a run of every active automation it triggers.
// Set params.IdempotencyKey so a retry starts nothing more.
func (r *Events) Send(ctx context.Context, params *SendEventParams) (*SendEventResponse, error) {
	out := new(SendEventResponse)
	if _, err := r.c.request(ctx, http.MethodPost, "/v1/events/send", nil, params, params.IdempotencyKey, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Create adds an event, with an optional schema its payloads must match.
func (r *Events) Create(ctx context.Context, params *CreateEventParams) (*CustomEvent, error) {
	return do[CustomEvent](ctx, r.c, http.MethodPost, "/v1/events", nil, params)
}

// List returns every event, with how often it was received.
func (r *Events) List(ctx context.Context) (*List[CustomEvent], error) {
	return do[List[CustomEvent]](ctx, r.c, http.MethodGet, "/v1/events", nil, nil)
}

// Get returns an event by ID or name.
func (r *Events) Get(ctx context.Context, event string) (*CustomEvent, error) {
	return do[CustomEvent](ctx, r.c, http.MethodGet, "/v1/events/"+pathID(event), nil, nil)
}

// Update replaces an event's schema.
func (r *Events) Update(ctx context.Context, event string, params *UpdateEventParams) (*CustomEvent, error) {
	return do[CustomEvent](ctx, r.c, http.MethodPatch, "/v1/events/"+pathID(event), nil, params)
}

// Delete deletes an event.
func (r *Events) Delete(ctx context.Context, event string) error {
	_, err := r.c.request(ctx, http.MethodDelete, "/v1/events/"+pathID(event), nil, nil, "", nil)
	return err
}

// Marketing reports the Marketing plan's usage and holds the broadcasts' settings.
type Marketing struct{ c *Client }

// Usage returns contacts, segments and marketing emails this month against the plan.
func (r *Marketing) Usage(ctx context.Context) (*MarketingUsage, error) {
	return do[MarketingUsage](ctx, r.c, http.MethodGet, "/v1/marketing/usage", nil, nil)
}

// GetSettings returns the postal address every broadcast shows and how many marketing emails a
// contact gets.
func (r *Marketing) GetSettings(ctx context.Context) (*MarketingSettings, error) {
	return do[MarketingSettings](ctx, r.c, http.MethodGet, "/v1/marketing/settings", nil, nil)
}

// UpdateSettings sets the postal address every broadcast shows and how many marketing emails a contact
// gets: both, so start from GetSettings to change one of them.
func (r *Marketing) UpdateSettings(ctx context.Context, params *MarketingSettings) (*MarketingSettings, error) {
	return do[MarketingSettings](ctx, r.c, http.MethodPut, "/v1/marketing/settings", nil, params)
}

// Analytics counts the workspace's emails per day.
type Analytics struct{ c *Client }

// Get returns the counts over the last 30 days, or the range and filters of params, which may be nil.
func (r *Analytics) Get(ctx context.Context, params *AnalyticsParams) (*AnalyticsReport, error) {
	var q url.Values
	if params != nil {
		q = url.Values{}
		if params.Days != 0 {
			q.Set("days", strconv.Itoa(params.Days))
		}
		for name, v := range map[string]string{"from": params.From, "to": params.To, "tz": params.TZ,
			"status": params.Status, "source": params.Source, "stream": params.Stream, "domain": params.Domain,
			"tag": params.Tag, "template_id": params.TemplateID} {
			if v != "" {
				q.Set(name, v)
			}
		}
	}
	return do[AnalyticsReport](ctx, r.c, http.MethodGet, "/v1/analytics", q, nil)
}

// APIKeys manages the workspace's API keys. A key cannot create one that may do more than itself.
type APIKeys struct{ c *Client }

// Create creates an API key. The response's Token is the key itself, returned only this once.
func (r *APIKeys) Create(ctx context.Context, params *CreateAPIKeyParams) (*CreateAPIKeyResponse, error) {
	return do[CreateAPIKeyResponse](ctx, r.c, http.MethodPost, "/v1/api-keys", nil, params)
}

// List returns the API keys, without their secret. params may be nil.
func (r *APIKeys) List(ctx context.Context, params *ListParams) (*List[APIKey], error) {
	return do[List[APIKey]](ctx, r.c, http.MethodGet, "/v1/api-keys", listQuery(params), nil)
}

// Pause stops an API key until it is resumed.
func (r *APIKeys) Pause(ctx context.Context, apiKeyID string) (*APIKey, error) {
	return do[APIKey](ctx, r.c, http.MethodPost, "/v1/api-keys/"+pathID(apiKeyID)+"/pause", nil, nil)
}

// Resume lets a paused API key work again. A restricted key cannot resume one that may do more.
func (r *APIKeys) Resume(ctx context.Context, apiKeyID string) (*APIKey, error) {
	return do[APIKey](ctx, r.c, http.MethodPost, "/v1/api-keys/"+pathID(apiKeyID)+"/resume", nil, nil)
}

// Revoke stops an API key at once, for good; it stays listed as revoked.
func (r *APIKeys) Revoke(ctx context.Context, apiKeyID string) (*APIKey, error) {
	return do[APIKey](ctx, r.c, http.MethodPost, "/v1/api-keys/"+pathID(apiKeyID)+"/revoke", nil, nil)
}

// Delete deletes an API key.
func (r *APIKeys) Delete(ctx context.Context, apiKeyID string) error {
	_, err := r.c.request(ctx, http.MethodDelete, "/v1/api-keys/"+pathID(apiKeyID), nil, nil, "", nil)
	return err
}

// Credits reads the workspace's credits. Credits are bought in the dashboard.
type Credits struct{ c *Client }

// Get returns the credit balance, the next expiry and the live recipients sent in the last
// 24 hours. params may be nil.
func (r *Credits) Get(ctx context.Context, params *CreditsParams) (*CreditsSummary, error) {
	var q url.Values
	if params != nil && params.TZ != "" {
		q = url.Values{"tz": {params.TZ}}
	}
	return do[CreditsSummary](ctx, r.c, http.MethodGet, "/v1/credits", q, nil)
}

// ListLedger returns every change of the credit balance, newest first. params may be nil.
func (r *Credits) ListLedger(ctx context.Context, params *ListParams) (*List[CreditLedgerEntry], error) {
	return do[List[CreditLedgerEntry]](ctx, r.c, http.MethodGet, "/v1/credits/ledger", listQuery(params), nil)
}

// Workspaces reads the workspace the API key belongs to.
type Workspaces struct{ c *Client }

// Usage returns the workspace's domains, members and request rate against its limits.
func (r *Workspaces) Usage(ctx context.Context) (*WorkspaceUsage, error) {
	return do[WorkspaceUsage](ctx, r.c, http.MethodGet, "/v1/workspaces/usage", nil, nil)
}

// ListAuditLog returns who changed what, and who signed in, newest first; kept for a year. It needs a
// key with the scope custom and the permission audit_log: read, which an Owner or Admin makes in the
// dashboard. params may be nil.
func (r *Workspaces) ListAuditLog(ctx context.Context, params *AuditLogParams) (*List[AuditLogEntry], error) {
	var q url.Values
	if p := params; p != nil {
		q = pageQuery(url.Values{}, p.Limit, p.Offset)
		for name, value := range map[string]string{"type": p.Type, "actor": p.Actor, "from": p.From, "to": p.To, "tz": p.TZ} {
			if value != "" {
				q.Set(name, value)
			}
		}
		if p.Days > 0 {
			q.Set("days", strconv.Itoa(p.Days))
		}
	}
	return do[List[AuditLogEntry]](ctx, r.c, http.MethodGet, "/v1/workspaces/audit-log", q, nil)
}
