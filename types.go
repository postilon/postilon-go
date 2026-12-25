package postilon

import (
	"encoding/json"
	"time"
)

// Request and response shapes of the Postilon API (https://postilon.com/docs/api). JSON names
// are the API's own. Optional request fields are left out when they are zero.

// Bool returns a pointer to v, for optional fields such as UpdateDomainParams.OpenTrackingEnabled.
func Bool(v bool) *bool { return &v }

// String returns a pointer to v, for optional fields such as UpdateDomainParams.InboundDomain.
func String(v string) *string { return &v }

// Int returns a pointer to v, for optional fields.
func Int(v int) *int { return &v }

// ListParams pages through a list, newest first. Limit defaults to 100 (at most 1000).
type ListParams struct {
	Limit  int
	Offset int
}

// List is one page of a list. Ask for the next with Offset + Count while HasMore is true.
type List[T any] struct {
	Object string `json:"object"`
	Data   []T    `json:"data"`
	// Count is the number of items in this page.
	Count int `json:"count"`
	// Total is the number of items that match in all.
	Total   int  `json:"total"`
	HasMore bool `json:"has_more"`
}

// Emails

// Tag is returned in webhook events for the email.
type Tag struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Attachment is a file sent with an email: Content (sent in Base64), the FileID of a file
// uploaded with Files.Upload, or in Path the public URL of a file, which Postilon downloads when it
// accepts the email. ContentID shows it inline in the HTML as cid:<ContentID>.
type Attachment struct {
	Filename    string `json:"filename,omitempty"`
	ContentType string `json:"content_type,omitempty"`
	Content     []byte `json:"content,omitempty"`
	FileID      string `json:"file_id,omitempty"`
	Path        string `json:"path,omitempty"`
	ContentID   string `json:"content_id,omitempty"`
	// SizeBytes is the file's size, in an email read from the API; it is ignored when sending.
	SizeBytes int `json:"size_bytes,omitempty"`
}

// EmailThrottle lets at most Limit emails with the same Key reach one person within Window; others
// fail and cost nothing.
type EmailThrottle struct {
	// Key is a name for this kind of email, such as low-stock: at most 100 characters.
	Key string `json:"key"`
	// Limit is 1 to 100; 0 means 1.
	Limit int `json:"limit,omitempty"`
	// Window is a whole number and a unit, such as "10 minutes", "1 day" or "2 weeks": 1 minute to
	// 30 days.
	Window string `json:"window"`
}

// EmailDigest makes one email of all those with the same Key to one person: the first waits for
// Window, and the others only add their variables to it. The content has {{digest.count}} and
// {{#each digest.items}}.
type EmailDigest struct {
	// Key is a name for this kind of email, such as comments: at most 100 characters.
	Key string `json:"key"`
	// Window is a whole number and a unit, such as "30 minutes" or "1 day": 1 minute to 30 days, from
	// the first email.
	Window string `json:"window"`
	// Count is how many requests the email stands for, in an email read from the API; it is ignored
	// when sending.
	Count int `json:"count,omitempty"`
}

// SendEmailParams is the body of POST /v1/emails.
type SendEmailParams struct {
	// From is hello@acme.com or Acme <hello@acme.com>. With a live key, the domain must be verified.
	From string   `json:"from"`
	To   []string `json:"to"`
	Cc   []string `json:"cc,omitempty"`
	Bcc  []string `json:"bcc,omitempty"`
	// Subject is required unless a template is set.
	Subject string `json:"subject,omitempty"`
	HTML    string `json:"html,omitempty"`
	Text    string `json:"text,omitempty"`
	// ReplyTo is one address, or up to 10 separated by commas, as in
	// "help@acme.com, Ops <ops@acme.com>" (the form Email.ReplyTo has).
	ReplyTo string `json:"reply_to,omitempty"`
	// TemplateID renders the template's published version; it is the template's ID or alias.
	TemplateID string `json:"template_id,omitempty"`
	// Variables fills {{ variable }} placeholders. A template's number variable takes a string
	// that is a number, such as "19.90".
	Variables map[string]string `json:"variables,omitempty"`
	// Values are more variables, of any type: lists for {{#each}}, objects, numbers and booleans.
	Values map[string]any `json:"-"`
	// Template is Resend's form of TemplateID and Variables; set one form or the other.
	Template    *TemplateRef `json:"template,omitempty"`
	Attachments []Attachment `json:"attachments,omitempty"`
	// Headers are extra email headers, such as X-Entity-Ref-ID.
	Headers map[string]string `json:"headers,omitempty"`
	Tags    []Tag             `json:"tags,omitempty"`
	// ScheduledAt sends the email at this time instead of now.
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
	// ExpiresAt is when the email is no longer of use, such as a sign-in code's: one not sent by then
	// fails, and its credits are returned. It must be after ScheduledAt.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	// Stream is the sending stream; empty means the API key's stream, else transactional.
	Stream string `json:"stream,omitempty"`
	// StoreContent set to false deletes the content right after sending instead of after 30 days.
	StoreContent *bool `json:"store_content,omitempty"`
	// Language chooses the template's translation, such as id or pt-BR. Without one in the language,
	// pt-BR takes pt, and then the template's main content. It needs a template.
	Language string `json:"language,omitempty"`
	// TopicID sends the email only to people who receive this topic; it fails for anyone who opted
	// out of it.
	TopicID string `json:"topic_id,omitempty"`
	// Throttle sends the person only so many of these emails in a time window. The email then has
	// one recipient.
	Throttle *EmailThrottle `json:"throttle,omitempty"`
	// Digest collects emails of this kind to the person into one; a later one returns the ID of the
	// email it joined. The email then has one recipient, no Attachments and no ScheduledAt. It does
	// not work in a batch.
	Digest *EmailDigest `json:"digest,omitempty"`
	// OpenTracking and ClickTracking say whether this email is tracked, whatever the domain's settings;
	// nil follows the domain.
	OpenTracking  *bool `json:"open_tracking,omitempty"`
	ClickTracking *bool `json:"click_tracking,omitempty"`

	// IdempotencyKey is sent as the Idempotency-Key header, not in the body. A retry with the
	// same key and body returns the original response instead of sending again; the same key
	// with a different body fails with 409 idempotency_key_reused.
	IdempotencyKey string `json:"-"`
}

// TemplateRef is a template to send with, as Resend's template field: a Postilon template ID or
// alias and its variables.
type TemplateRef struct {
	// ID is the template's ID or its alias.
	ID        string            `json:"id"`
	Variables map[string]string `json:"variables,omitempty"`
	// Values are more variables, of any type, as in SendEmailParams.
	Values map[string]any `json:"-"`
}

// MarshalJSON sends Variables and Values as one variables object.
func (p SendEmailParams) MarshalJSON() ([]byte, error) {
	type params SendEmailParams
	return json.Marshal(struct {
		params
		Variables map[string]any `json:"variables,omitempty"`
	}{params(p), allVariables(p.Variables, p.Values)})
}

// MarshalJSON sends Variables and Values as one variables object.
func (t TemplateRef) MarshalJSON() ([]byte, error) {
	type ref TemplateRef
	return json.Marshal(struct {
		ref
		Variables map[string]any `json:"variables,omitempty"`
	}{ref(t), allVariables(t.Variables, t.Values)})
}

// MarshalJSON sends Variables and Values as one variables object.
func (e BatchEmail) MarshalJSON() ([]byte, error) {
	type email BatchEmail
	return json.Marshal(struct {
		email
		Variables map[string]any `json:"variables,omitempty"`
	}{email(e), allVariables(e.Variables, e.Values)})
}

// allVariables is both maps in one; a name in both has its value from values.
func allVariables(variables map[string]string, values map[string]any) map[string]any {
	all := make(map[string]any, len(variables)+len(values))
	for k, v := range variables {
		all[k] = v
	}
	for k, v := range values {
		all[k] = v
	}
	return all
}

// EmailVariables are the variables an email was sent with. A list or an object is its JSON text.
type EmailVariables map[string]string

func (v *EmailVariables) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil || raw == nil {
		return err
	}
	*v = make(EmailVariables, len(raw))
	for k, value := range raw {
		var s string
		if json.Unmarshal(value, &s) != nil {
			s = string(value)
		}
		(*v)[k] = s
	}
	return nil
}

// SendEmailResponse is the answer to Emails.Send.
type SendEmailResponse struct {
	ID string `json:"id"`
	// Status is queued or scheduled.
	Status string   `json:"status"`
	From   string   `json:"from"`
	To     []string `json:"to"`
	// Environment is live or test.
	Environment string     `json:"environment"`
	CreditsUsed int        `json:"credits_used"`
	ScheduledAt *time.Time `json:"scheduled_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

// BatchEmail is one email of a batch, with its own recipient, variables and send time.
type BatchEmail struct {
	To        string            `json:"to"`
	Variables map[string]string `json:"variables,omitempty"`
	// Language chooses the template's translation for this email, as in SendEmailParams.
	Language string `json:"language,omitempty"`
	// Values are more variables, of any type, as in SendEmailParams.
	Values map[string]any `json:"-"`
	// ScheduledAt sends this email at this time instead of now.
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
}

// SendBatchParams is the body of POST /v1/emails/batch.
type SendBatchParams struct {
	From string `json:"from"`
	// ReplyTo is one address, or up to 10 separated by commas, for every email.
	ReplyTo    string `json:"reply_to,omitempty"`
	Subject    string `json:"subject,omitempty"`
	HTML       string `json:"html,omitempty"`
	Text       string `json:"text,omitempty"`
	TemplateID string `json:"template_id,omitempty"`
	// Template is Resend's form of TemplateID, with only its ID: the variables go on each BatchEmail.
	Template *TemplateRef `json:"template,omitempty"`
	// Stream is the sending stream of the whole batch; empty means the API key's stream, else
	// transactional.
	Stream string `json:"stream,omitempty"`
	// TopicID sends the emails only to people who receive this topic; an email to anyone who opted
	// out of it fails.
	TopicID string `json:"topic_id,omitempty"`
	// Throttle sends each person only so many of these emails in a time window.
	Throttle *EmailThrottle `json:"throttle,omitempty"`
	// OpenTracking and ClickTracking say whether these emails are tracked, whatever the domain's settings;
	// nil follows the domain.
	OpenTracking  *bool `json:"open_tracking,omitempty"`
	ClickTracking *bool `json:"click_tracking,omitempty"`
	// ExpiresAt is when these emails are no longer of use, as in SendEmailParams.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	// Batch holds 1 to 1,000 emails.
	Batch []BatchEmail `json:"batch"`
}

// BatchValidation says what an email that cannot be sent does to its batch, as in Resend.
type BatchValidation string

const (
	// BatchValidationStrict, the default, refuses the whole batch.
	BatchValidationStrict BatchValidation = "strict"
	// BatchValidationPermissive leaves the email out, lists it in SendBatchResponse.Errors and
	// sends the others.
	BatchValidationPermissive BatchValidation = "permissive"
)

// SendBatchOptions are the optional settings of SendBatch and SendBatchEmails, sent as headers.
type SendBatchOptions struct {
	// IdempotencyKey covers the whole batch, as SendEmailParams.IdempotencyKey does one email.
	IdempotencyKey string
	Validation     BatchValidation
}

// SendBatchResponse lists the emails a batch queued, in the order of the request.
type SendBatchResponse struct {
	Object string        `json:"object"`
	Count  int           `json:"count"`
	Data   []BatchResult `json:"data"`
	// Errors lists the emails a batch with BatchValidationPermissive left out.
	Errors []BatchError `json:"errors,omitempty"`
}

// BatchError says why a batch left out an email. Index is its place in the request, from 0.
type BatchError struct {
	Index   int    `json:"index"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// BatchResult is one email a batch queued.
type BatchResult struct {
	ID     string `json:"id"`
	To     string `json:"to"`
	Status string `json:"status"`
}

// ResendEmailParams is the body of POST /v1/emails/{id}/resend.
type ResendEmailParams struct {
	// To sends it to these addresses instead of the people it went to, without a cc or bcc.
	To []string `json:"to,omitempty"`
	// IdempotencyKey is sent as the Idempotency-Key header.
	IdempotencyKey string `json:"-"`
}

// UpdateEmailParams is the body of PATCH /v1/emails/{id}, which reschedules a scheduled email.
type UpdateEmailParams struct {
	// ScheduledAt is the new time to send at, in the future.
	ScheduledAt time.Time `json:"scheduled_at"`
}

// ListEmailEventsParams are the options of Emails.ListEvents.
type ListEmailEventsParams struct {
	// After is the NextCursor of the page before; empty starts with the oldest event.
	After string
	// Types keeps these event types, such as email.delivered; empty keeps all.
	Types []string
	// Since keeps events that happened at this time (RFC 3339) or later.
	Since string
	// Limit is 100 when 0, at most 1000.
	Limit int
}

// EmailEventPage is a page of email events, oldest first.
type EmailEventPage struct {
	// Data has the same objects as a webhook gets, their Data an EmailEventData whose Status is the
	// email's status now.
	Data []WebhookEvent `json:"data"`
	// HasMore says whether more events are ready.
	HasMore bool `json:"has_more"`
	// NextCursor is the After of the next call, also when HasMore is false; empty when no event was
	// found yet.
	NextCursor string `json:"next_cursor"`
}

// ListEmailsParams filters GET /v1/emails.
type ListEmailsParams struct {
	Limit  int
	Offset int
	// Status is an email status, such as bounced.
	Status string
	// Q searches the subject, ID, sender and recipients.
	Q string
	// Source is api or smtp.
	Source string
	// Days keeps emails created in the last N days; From and To win over it.
	Days int
	// From keeps emails created on this day (YYYY-MM-DD) or later, To on this day or earlier.
	From, To string
	// TZ is an IANA time zone for From and To, UTC when empty.
	TZ string
	// Stream keeps emails sent in this stream.
	Stream string
	// APIKeyID keeps emails sent with this API key, through the API or the SMTP relay.
	APIKeyID string
	// Tag keeps emails with this tag: name:value, such as category:receipt, or a tag's name for
	// all its values.
	Tag string
	// TemplateID keeps emails sent with this template.
	TemplateID string
	// Recipient keeps emails to this address: the first one in To, with or without a name.
	Recipient string
}

// CheckEmailParams is an email or template to check; placeholders may stay in.
type CheckEmailParams struct {
	// From also has the sender checked: its domain is verified, and it is not a no-reply address.
	From    string `json:"from,omitempty"`
	Subject string `json:"subject,omitempty"`
	HTML    string `json:"html,omitempty"`
	Text    string `json:"text,omitempty"`
}

// EmailCheck is what a check found.
type EmailCheck struct {
	// Passed is whether no issue is an error.
	Passed bool         `json:"passed"`
	Issues []EmailIssue `json:"issues"`
	// Links are the email's links and images, each once.
	Links []CheckedLink `json:"links"`
	// Spam is how much the content looks like spam; nil for an email over 500 KB, and when no score
	// could be had.
	Spam *SpamScore `json:"spam"`
}

// SpamScore is SpamAssassin's opinion of an email's content; it knows nothing of the sender's
// reputation.
type SpamScore struct {
	// Score is better when lower. From Threshold, 5, SpamAssassin calls an email spam.
	Score     float64 `json:"score"`
	Threshold float64 `json:"threshold"`
	// Rules are what raises the score, the most first.
	Rules []SpamRule `json:"rules"`
}

// SpamRule is something about an email that raises its spam score.
type SpamRule struct {
	// Name is SpamAssassin's, such as SUBJ_ALL_CAPS.
	Name        string  `json:"name"`
	Score       float64 `json:"score"`
	Description string  `json:"description"`
}

// EmailValidation is whether mail to an address is likely to arrive.
type EmailValidation struct {
	Email string `json:"email"`
	// Result is deliverable, risky or undeliverable.
	Result string `json:"result"`
	// Reason is why the address is not deliverable, empty when it is: invalid_syntax, no_mail_server,
	// mailbox_not_found, disposable, random, role_address or low_confidence; new ones may be added.
	Reason string `json:"reason"`
	// Checks is nil when the address was not looked up.
	Checks *AddressChecks `json:"checks"`
	// CreditsUsed is 40, or 0 with a test key or when the address was not looked up.
	CreditsUsed int `json:"credits_used"`
}

// EmailValidationList is the answer of Emails.ValidateBatch, the addresses in the order of the
// request. An address without an answer has the Result unknown and the Reason unavailable, and cost
// nothing.
type EmailValidationList struct {
	Data        []EmailValidation `json:"data"`
	CreditsUsed int               `json:"credits_used"`
}

// SharedEmail is the answer of Emails.Share.
type SharedEmail struct {
	// URL is the page that shows the email. Links in the email do not work there.
	URL string `json:"url"`
	// ExpiresAt is when the link stops working, 48 hours after it was made.
	ExpiresAt time.Time `json:"expires_at"`
}

// AddressChecks is how sure Postilon is that each is true of an address: low, medium or high, empty
// without an answer.
type AddressChecks struct {
	// Syntax is that it is written as an address.
	Syntax string `json:"syntax"`
	// DNS is that the domain can receive email.
	DNS string `json:"dns"`
	// Mailbox is that the mailbox exists.
	Mailbox string `json:"mailbox"`
	// Disposable is that it is a temporary address.
	Disposable string `json:"disposable"`
	// Role is that it belongs to a role, such as info@, not a person.
	Role string `json:"role"`
	// Random is that it looks like random text.
	Random string `json:"random"`
}

// EmailIssue is a problem in an email.
type EmailIssue struct {
	// Code is such as broken_link or missing_text; new ones may be added.
	Code string `json:"code"`
	// Severity is error, which breaks the email, or warning, which may hurt how it is delivered or shown.
	Severity string `json:"severity"`
	Message  string `json:"message"`
	// Clients are the email apps a limited_support issue is about, such as "Outlook for Windows (classic)".
	Clients []string `json:"clients,omitempty"`
}

// CheckedLink is a link or image of an email.
type CheckedLink struct {
	URL string `json:"url"`
	// Type is link or image.
	Type string `json:"type"`
	// Status is ok, broken (not found), unreachable (no answer, or a server error), unverified (the
	// site refused the check) or skipped (it has a placeholder, or comes after the first 50).
	Status string `json:"status"`
	// StatusCode is the HTTP status; 0 without an answer.
	StatusCode int `json:"status_code"`
}

// EmailEvent is something that happened to an email, such as email.delivered.
type EmailEvent struct {
	ID         string            `json:"id"`
	EmailID    string            `json:"email_id"`
	EventType  string            `json:"event_type"`
	Recipient  string            `json:"recipient"`
	Metadata   map[string]string `json:"metadata,omitempty"`
	OccurredAt time.Time         `json:"occurred_at"`
}

// Email is a sent email. Its content is deleted 30 days after it was created, or right after
// sending with StoreContent false;
// ContentPurgedAt then says when.
type Email struct {
	ID          string            `json:"id"`
	WorkspaceID string            `json:"workspace_id"`
	From        string            `json:"from"`
	To          []string          `json:"to"`
	Cc          []string          `json:"cc,omitempty"`
	Bcc         []string          `json:"bcc,omitempty"`
	ReplyTo     string            `json:"reply_to,omitempty"`
	Subject     string            `json:"subject"`
	HTML        string            `json:"html,omitempty"`
	Text        string            `json:"text,omitempty"`
	Attachments []Attachment      `json:"attachments,omitempty"`
	Variables   EmailVariables    `json:"variables,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
	TemplateID  string            `json:"template_id,omitempty"`
	Tags        []Tag             `json:"tags,omitempty"`
	// Status is scheduled, queued, sent, delivered, opened, clicked, bounced, complained,
	// suppressed, failed or canceled.
	Status string `json:"status"`
	// Environment is live or test.
	Environment string `json:"environment"`
	// Transport is rest_api, rest_api_batch or smtp_relay.
	Transport string `json:"transport"`
	// Stream is the sending stream, such as transactional.
	Stream string `json:"stream"`
	// Source is api or smtp; empty in the answer to Emails.Cancel.
	Source          string       `json:"source,omitempty"`
	CreditsUsed     int          `json:"credits_used"`
	DKIMSigned      bool         `json:"dkim_signed"`
	Events          []EmailEvent `json:"events"`
	ScheduledAt     *time.Time   `json:"scheduled_at,omitempty"`
	ExpiresAt       *time.Time   `json:"expires_at,omitempty"`
	SentAt          *time.Time   `json:"sent_at,omitempty"`
	DeliveredAt     *time.Time   `json:"delivered_at,omitempty"`
	CreatedAt       time.Time    `json:"created_at"`
	ContentPurgedAt *time.Time   `json:"content_purged_at,omitempty"`
	// MessageID is the Message-ID header recipients see, once sent.
	MessageID string `json:"message_id,omitempty"`
	// APIKeyID is the API key that sent it; empty for emails sent from the dashboard and
	// broadcasts.
	APIKeyID string `json:"api_key_id,omitempty"`
	// Language is the language it was sent with, which chose the template's translation.
	Language string `json:"language,omitempty"`
	// TopicID is the topic it was sent with; empty without one.
	TopicID string `json:"topic_id,omitempty"`
	// Throttle is the throttle it was sent with; nil without one.
	Throttle *EmailThrottle `json:"throttle,omitempty"`
	// Digest is the digest it was sent with; nil without one.
	Digest *EmailDigest `json:"digest,omitempty"`
	// OpenTracking and ClickTracking are set when the send said whether to track the email; nil
	// when the domain's settings decided.
	OpenTracking  *bool `json:"open_tracking,omitempty"`
	ClickTracking *bool `json:"click_tracking,omitempty"`
}

// Domains

// DNSRecord is a record a domain needs at its DNS provider.
type DNSRecord struct {
	Type     string `json:"type"`
	Name     string `json:"name"`
	Value    string `json:"value"`
	Priority *int   `json:"priority,omitempty"`
	Purpose  string `json:"purpose"`
	// Status is pending or verified.
	Status string `json:"status"`
	// Required is false for a recommended record (DMARC), which is not needed to verify the domain.
	Required bool `json:"required"`
}

// Domain is a sending domain.
type Domain struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	DomainName  string `json:"domain_name"`
	// Status is pending, verified or failed.
	Status               string      `json:"status"`
	DKIMSelector         string      `json:"dkim_selector"`
	DKIMPublicKey        string      `json:"dkim_public_key"`
	DMARCRecord          string      `json:"dmarc_record"`
	ReturnPathDomain     string      `json:"return_path_domain"`
	DNSRecords           []DNSRecord `json:"dns_records"`
	OpenTrackingEnabled  bool        `json:"open_tracking_enabled"`
	ClickTrackingEnabled bool        `json:"click_tracking_enabled"`
	// TLS is opportunistic, or enforced: email is not delivered to servers without TLS.
	TLS string `json:"tls"`
	// InboundDomain is the domain (or its subdomain) that receives email; empty while inbound is off.
	InboundDomain string `json:"inbound_domain"`
	// InboundRecord is the MX record the inbound domain needs; set on a single domain while
	// inbound is on.
	InboundRecord *DNSRecord `json:"inbound_record,omitempty"`
	// DNSProvider is who hosts the domain's DNS, such as Cloudflare or Route 53, detected from its
	// NS records (Other when not recognized); empty until detected.
	DNSProvider string `json:"dns_provider"`
	// VerifiedElsewhere: another workspace has this domain verified. It moves here once this
	// workspace's records replace theirs in DNS and Domains.Verify finds them. Set on a single domain
	// that is not verified yet.
	VerifiedElsewhere bool `json:"verified_elsewhere,omitempty"`
	// DKIMMissingSince is since when DNS has not had the DKIM record of this verified domain; nil while
	// the record is there.
	DKIMMissingSince *time.Time `json:"dkim_missing_since,omitempty"`
	VerifiedAt       *time.Time `json:"verified_at,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
}

// CreateDomainParams is the body of POST /v1/domains.
type CreateDomainParams struct {
	DomainName string `json:"domain_name"`
	// CustomReturnPath is the return path's subdomain, as in Resend ("send" makes it
	// send.<domain>); empty means bounces. It cannot be changed once the domain is added.
	CustomReturnPath string `json:"custom_return_path,omitempty"`
	// TLS is opportunistic (when empty) or enforced: email is not delivered to servers without TLS.
	TLS string `json:"tls,omitempty"`
}

// UpdateDomainParams changes a domain. Nil fields are left as they are.
type UpdateDomainParams struct {
	OpenTrackingEnabled  *bool `json:"open_tracking_enabled,omitempty"`
	ClickTrackingEnabled *bool `json:"click_tracking_enabled,omitempty"`
	// TLS is opportunistic, or enforced: email is not delivered to servers without TLS.
	TLS *string `json:"tls,omitempty"`
	// InboundDomain receives email on this domain or a subdomain of it; "" turns inbound off.
	InboundDomain *string `json:"inbound_domain,omitempty"`
}

// DMARCReportParams is how many days Domains.DMARCReport goes back.
type DMARCReportParams struct {
	// Days is 7, 30 (the default) or 90.
	Days int
}

// DMARCReport is a domain's DMARC record, and what mail providers reported about the mail sent in
// its name.
type DMARCReport struct {
	// Host is where the record is, or belongs: _dmarc.<domain>.
	Host string `json:"host"`
	// Record is the record DNS has now, empty without one, and Policy its policy: none, quarantine or
	// reject.
	Record string `json:"record"`
	Policy string `json:"policy"`
	// Reporting is whether the record sends reports to Postilon, and SuggestedRecord one that does.
	Reporting       bool   `json:"reporting"`
	SuggestedRecord string `json:"suggested_record"`
	Days            int    `json:"days"`
	Reports         int    `json:"reports"`
	// Reporters are who sent reports, such as google.com.
	Reporters []string `json:"reporters"`
	// FirstReportAt is the day the oldest report covers, LastReportAt when the newest arrived.
	FirstReportAt *time.Time `json:"first_report_at"`
	LastReportAt  *time.Time `json:"last_report_at"`
	Messages      int        `json:"messages"`
	// Passed counts the messages that passed DMARC: SPF or DKIM, for the domain itself.
	Passed int `json:"passed"`
	// Sources are the senders with most messages first, at most 100.
	Sources []DMARCSource `json:"sources"`
}

// DMARCSource is a sender of mail in a domain's name.
type DMARCSource struct {
	// Name is Postilon, the organization the servers belong to, such as google.com, or an IP address.
	Name     string `json:"name"`
	Postilon bool   `json:"postilon"`
	// IPs counts the IP addresses it sent from.
	IPs         int `json:"ips"`
	Messages    int `json:"messages"`
	Passed      int `json:"passed"`
	DKIM        int `json:"dkim"`
	SPF         int `json:"spf"`
	Quarantined int `json:"quarantined"`
	Rejected    int `json:"rejected"`
}

// DomainConnectLink is how a domain's DNS provider can add its records.
type DomainConnectLink struct {
	Object string `json:"object"`
	// Supported is whether the provider can; only Cloudflare for now. The other fields are set when it is.
	Supported   bool   `json:"supported"`
	DNSProvider string `json:"dns_provider,omitempty"`
	// Links is empty when DNS has every record.
	Links []DomainConnectURL `json:"links,omitempty"`
}

// DomainConnectURL is a page of the DNS provider that adds records; Purpose is mail.
type DomainConnectURL struct {
	Purpose string `json:"purpose"`
	URL     string `json:"url"`
}

// DomainVerification is the answer to Domains.Verify.
type DomainVerification struct {
	Domain          Domain          `json:"domain"`
	DNSVerification DNSVerification `json:"dns_verification"`
}

// DNSVerification says which of a domain's records were found in DNS.
type DNSVerification struct {
	DNSLookupPerformed   bool   `json:"dns_lookup_performed"`
	DKIMHost             string `json:"dkim_host"`
	DKIMFoundInDNS       bool   `json:"dkim_found_in_dns"`
	ReturnPathFoundInDNS bool   `json:"return_path_found_in_dns"`
	DMARCFoundInDNS      bool   `json:"dmarc_found_in_dns"`
	// InboundMXFoundInDNS is set while inbound is on.
	InboundMXFoundInDNS *bool `json:"inbound_mx_found_in_dns,omitempty"`
	// Mode is verified or pending_dns_propagation.
	Mode string `json:"mode"`
	// Problems are, while the domain is not verified, the mistakes seen in records that DNS has. A
	// record that DNS does not have at all is not listed.
	Problems []DNSProblem `json:"problems,omitempty"`
}

// DNSProblem is a mistake in a DNS record.
type DNSProblem struct {
	// Record is dkim, return_path or dmarc.
	Record string `json:"record"`
	// Code is name_doubled (the domain is in the name twice), wrong_name (the subdomain is missing from
	// the name), wrong_value, value_cut, value_quoted (quote marks in the value) or not_a_cname (an A
	// record, or a proxy).
	Code string `json:"code"`
	// Message is what is wrong and how to correct it.
	Message string `json:"message"`
}

// TrackingDomain is a domain's custom tracking subdomain, such as links.acme.com. Hostname is
// empty when the domain has none.
type TrackingDomain struct {
	DomainID string `json:"domain_id"`
	Hostname string `json:"hostname"`
	// Status is pending, active or failed. Until it is active, tracking uses track.postilon.com.
	Status    string     `json:"status"`
	Error     string     `json:"error,omitempty"`
	CheckedAt *time.Time `json:"checked_at"`
	CreatedAt time.Time  `json:"created_at"`
	// Record is the CNAME to add at the DNS provider, without a proxy.
	Record *DNSRecord `json:"record,omitempty"`
	// Available is false while Postilon cannot set up tracking subdomains.
	Available bool `json:"available"`
}

// SetTrackingDomainParams is the body of PUT /v1/domains/{id}/tracking.
type SetTrackingDomainParams struct {
	// Subdomain is one label, such as links for links.acme.com.
	Subdomain string `json:"subdomain"`
}

// Templates

// Template is a stored subject, HTML and text with {{ variable }} placeholders. Its fields are
// the draft; emails are sent with the version last published (Templates.Publish).
type Template struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	// Type is template, or layout: one that holds what templates share around {{ @content }}.
	Type string `json:"type"`
	Name string `json:"name"`
	// Alias works wherever the template's ID does; nil for none.
	Alias *string `json:"alias"`
	// Folder is the folder the template is kept in, by name; nil for none.
	Folder          *string            `json:"folder"`
	SubjectTemplate string             `json:"subject_template"`
	HTMLTemplate    string             `json:"html_template"`
	TextTemplate    string             `json:"text_template"`
	Variables       []TemplateVariable `json:"variables"`
	// Design belongs to the dashboard's visual editor; null for a template written as HTML.
	Design json.RawMessage `json:"design"`
	// Translations is the content in other languages; an email's Language chooses one.
	Translations []TemplateTranslation `json:"translations"`
	// LayoutID is the layout the content is sent in; nil for none.
	LayoutID *string `json:"layout_id"`
	// Status is draft until the template is first published, then published.
	Status      string     `json:"status"`
	PublishedAt *time.Time `json:"published_at"`
	// HasUnpublishedVersions is whether the draft differs from the published version.
	HasUnpublishedVersions bool      `json:"has_unpublished_versions"`
	UpdatedAt              time.Time `json:"updated_at"`
	CreatedAt              time.Time `json:"created_at"`
}

// TemplateVariable is a variable a template declares. An email that leaves it out, or sends it
// empty, gets FallbackValue; one without a fallback must be given (422
// missing_template_variable), and a number variable takes a number (422
// invalid_template_variable).
type TemplateVariable struct {
	// Key is letters, digits and underscores, as in {{ order_id }}.
	Key string `json:"key"`
	// Type is string (also when empty), number or list, for {{#each}}.
	Type string `json:"type,omitempty"`
	// FallbackValue is a string for a string variable, a number (float64 when decoded) for a
	// number variable, or nil for none, as always for a list.
	FallbackValue any `json:"fallback_value"`
}

// CreateEditorSessionParams is the body of POST /v1/templates/{id}/editor-sessions.
type CreateEditorSessionParams struct {
	// Origins are the sites that may show the editor, 1 to 10, such as https://app.acme.com;
	// http://localhost:3000 works too.
	Origins []string `json:"origins"`
	// Customer is your own ID or name for whoever edits, up to 100 characters. Their uploaded images
	// are shown only to the same customer, and the audit log names them. The template's ID when empty.
	Customer string `json:"customer,omitempty"`
	// CanPublish lets them publish. Without it they save drafts, which you publish with Publish.
	CanPublish bool `json:"can_publish,omitempty"`
	// ExpiresIn is the seconds until the session ends, 300 to 43200 (12 hours); an hour when 0.
	ExpiresIn int `json:"expires_in,omitempty"`
}

// EditorSession lets someone without a Postilon account edit one template.
type EditorSession struct {
	ID         string    `json:"id"`
	TemplateID string    `json:"template_id"`
	Origins    []string  `json:"origins"`
	Customer   string    `json:"customer"`
	CanPublish bool      `json:"can_publish"`
	ExpiresAt  time.Time `json:"expires_at"`
	CreatedAt  time.Time `json:"created_at"`
	// URL is the address for the iframe. It holds the session's token and is shown only here: give it
	// to nobody but the person who edits.
	URL string `json:"url"`
}

// TemplateVersion is a version a template was published in. The highest is the one emails use.
type TemplateVersion struct {
	TemplateID string `json:"template_id"`
	// Version counts from 1.
	Version         int       `json:"version"`
	SubjectTemplate string    `json:"subject_template"`
	PublishedAt     time.Time `json:"published_at"`
	// The rest is there from GetVersion only.
	HTMLTemplate string                `json:"html_template,omitempty"`
	TextTemplate string                `json:"text_template,omitempty"`
	Variables    []TemplateVariable    `json:"variables,omitempty"`
	Design       json.RawMessage       `json:"design,omitempty"`
	Translations []TemplateTranslation `json:"translations,omitempty"`
	LayoutID     *string               `json:"layout_id,omitempty"`
}

// TemplateTranslation is a template's content in another language. Without a subject it takes the
// main one, and without HTML and text the main body.
type TemplateTranslation struct {
	// Language is a language tag, such as id or pt-BR; each language once.
	Language        string `json:"language"`
	SubjectTemplate string `json:"subject_template,omitempty"`
	HTMLTemplate    string `json:"html_template,omitempty"`
	TextTemplate    string `json:"text_template,omitempty"`
	// Design is as in Template.
	Design json.RawMessage `json:"design,omitempty"`
}

// CreateTemplateParams is the body of POST /v1/templates. Name is required.
type CreateTemplateParams struct {
	Name string `json:"name"`
	// Alias is unique in the workspace (409 template_alias_taken): 1 to 64 lowercase letters,
	// digits, hyphens and underscores, such as reset-password.
	Alias string `json:"alias,omitempty"`
	// Folder is the folder to keep the template in, by name: one line of at most 60 characters.
	Folder          string `json:"folder,omitempty"`
	SubjectTemplate string `json:"subject_template,omitempty"`
	HTMLTemplate    string `json:"html_template,omitempty"`
	TextTemplate    string `json:"text_template,omitempty"`
	// Variables holds at most 50, each key once.
	Variables []TemplateVariable `json:"variables,omitempty"`
	// Design is the dashboard's visual editor's blocks and theme, as Template.Design returns them.
	Design json.RawMessage `json:"design,omitempty"`
	// Translations is the content in other languages, at most 50.
	Translations []TemplateTranslation `json:"translations,omitempty"`
	// Type is template (also when empty) or layout, whose HTML and text each need {{ @content }}
	// once, where the content of the templates that use it goes. It cannot change later.
	Type string `json:"type,omitempty"`
	// LayoutID is the layout to send the content in, by its ID or alias.
	LayoutID string `json:"layout_id,omitempty"`
}

// UpdateTemplateParams changes a template's draft. Empty fields keep their current value.
type UpdateTemplateParams struct {
	Name string `json:"name,omitempty"`
	// Alias replaces the alias; nil keeps it and a pointer to "" removes it.
	Alias *string `json:"alias,omitempty"`
	// Folder replaces the folder; nil keeps it and a pointer to "" takes the template out.
	Folder          *string `json:"folder,omitempty"`
	SubjectTemplate string  `json:"subject_template,omitempty"`
	HTMLTemplate    string  `json:"html_template,omitempty"`
	TextTemplate    string  `json:"text_template,omitempty"`
	// Variables replaces the list; nil and empty keep it.
	Variables []TemplateVariable `json:"variables,omitempty"`
	// Design replaces the visual editor's design; nil keeps it, unless HTMLTemplate is set, and
	// json.RawMessage("null") makes it an HTML template.
	Design json.RawMessage `json:"design,omitempty"`
	// Translations replaces the whole list; nil keeps it and a pointer to an empty list clears it.
	Translations *[]TemplateTranslation `json:"translations,omitempty"`
	// LayoutID replaces the layout; nil keeps it and a pointer to "" removes it.
	LayoutID *string `json:"layout_id,omitempty"`
}

// Files

// UploadFileParams is the body of POST /v1/files. Content is sent in Base64.
type UploadFileParams struct {
	Filename    string `json:"filename"`
	ContentType string `json:"content_type,omitempty"`
	Content     []byte `json:"content"`
}

// File is an uploaded attachment, to send as Attachment{FileID: file.ID}.
type File struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	SizeBytes   int    `json:"size_bytes"`
	// Deprecated: files do not expire; they stay until deleted.
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

// Suppressions

// Suppression is an address Postilon does not send to.
type Suppression struct {
	ID           string `json:"id"`
	WorkspaceID  string `json:"workspace_id"`
	EmailAddress string `json:"email_address"`
	// Reason is hard_bounce, complaint, unsubscribe or manual.
	Reason string `json:"reason"`
	// Stream is the stream the address is suppressed in; empty means every stream.
	Stream        string    `json:"stream,omitempty"`
	SourceEmailID string    `json:"source_email_id,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

// ImportSuppressionsParams is a CSV file of addresses for POST /v1/suppressions/import.
type ImportSuppressionsParams struct {
	// Filename defaults to suppressions.csv.
	Filename string
	// Content is the CSV file, up to 20 MB. Of its columns, email is needed, and reason and stream are
	// read; a file with only addresses, one on each line, needs no header row.
	Content []byte
	// Reason is for rows without a reason Postilon knows; it defaults to manual.
	Reason string
	// Stream is for rows without a stream; empty means every stream.
	Stream string
}

// SuppressionImport is the result of a CSV import of suppressions.
type SuppressionImport struct {
	// Rows in the file, without the header.
	Rows  int `json:"rows"`
	Added int `json:"added"`
	// Existing rows were already on the list, or are repeated in the file.
	Existing int `json:"existing"`
	// Invalid rows have no valid address.
	Invalid int `json:"invalid"`
}

// CreateSuppressionParams is the body of POST /v1/suppressions.
type CreateSuppressionParams struct {
	EmailAddress string `json:"email_address"`
	// Reason defaults to manual.
	Reason string `json:"reason,omitempty"`
	// Stream suppresses the address in one stream only; empty means every stream.
	Stream string `json:"stream,omitempty"`
}

// Streams

// DefaultStream is the stream every workspace has. It cannot be changed or deleted.
const DefaultStream = "transactional"

// Stream separates part of a workspace's email, with its own stats and suppressions.
type Stream struct {
	// Name is 1 to 32 lowercase letters, digits or hyphens, not starting with a hyphen. It never
	// changes.
	Name        string `json:"name"`
	Description string `json:"description"`
	// Default is true for the transactional stream.
	Default   bool      `json:"default"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateStreamParams is the body of POST /v1/streams.
type CreateStreamParams struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// UpdateStreamParams is the body of PATCH /v1/streams/{name}. An empty Description clears it.
type UpdateStreamParams struct {
	Description string `json:"description"`
}

// Inbound

// InboundAttachment describes an attachment of a received email; download it with
// Inbound.Attachment.
type InboundAttachment struct {
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	// Size is in bytes.
	Size int `json:"size"`
	// ContentID is set for an inline image the HTML shows as cid:<ContentID>.
	ContentID string `json:"content_id,omitempty"`
	// DownloadURL downloads the file without an API key until ExpiresAt, 72 hours after the event or
	// the answer. In webhook events and Inbound.Get; empty when the email is marked as spam.
	DownloadURL string     `json:"download_url,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

// InboundEmail is an email received on an inbound domain, one per recipient. Its content is
// deleted 30 days after it arrived; ContentPurgedAt then says when.
type InboundEmail struct {
	ID           string `json:"id"`
	WorkspaceID  string `json:"workspace_id"`
	DomainID     string `json:"domain_id"`
	EnvelopeFrom string `json:"envelope_from"`
	// Recipient is the address it was delivered to.
	Recipient string   `json:"recipient"`
	RemoteIP  string   `json:"remote_ip"`
	From      string   `json:"from"`
	To        []string `json:"to"`
	Cc        []string `json:"cc"`
	ReplyTo   string   `json:"reply_to"`
	Subject   string   `json:"subject"`
	MessageID string   `json:"message_id"`
	InReplyTo string   `json:"in_reply_to"`
	// InReplyToEmailID is your email this one answers, when Postilon sent it.
	InReplyToEmailID string `json:"in_reply_to_email_id,omitempty"`
	References       string `json:"references"`
	Text             string `json:"text"`
	HTML             string `json:"html"`
	// Headers is only set by Inbound.Get.
	Headers     map[string][]string `json:"headers,omitempty"`
	Attachments []InboundAttachment `json:"attachments"`
	SizeBytes   int                 `json:"size_bytes"`
	// SPF, DKIM and DMARC are pass, fail, softfail, neutral, none, temperror or permerror.
	SPF   string `json:"spf"`
	DKIM  string `json:"dkim"`
	DMARC string `json:"dmarc"`
	// Spam is true when the sender's domain failed DMARC and asks receivers to quarantine or
	// reject it.
	Spam            bool       `json:"spam"`
	CreditsUsed     int        `json:"credits_used"`
	ContentPurgedAt *time.Time `json:"content_purged_at,omitempty"`
	// Forwards is only set by Inbound.Get.
	Forwards  []InboundForward `json:"forwards,omitempty"`
	CreatedAt time.Time        `json:"created_at"`
}

// InboundForward is one time a received email was forwarded, or could not be.
type InboundForward struct {
	To []string `json:"to"`
	// Automatic is true for a forwarding rule's.
	Automatic bool `json:"automatic"`
	// EmailID is the forwarded email; empty when it could not be sent.
	EmailID string `json:"email_id"`
	// Status is the forwarded email's, or not_sent.
	Status string `json:"status"`
	// Error says why it could not be sent.
	Error     string    `json:"error,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// ForwardInboundParams is the body of Inbound.Forward.
type ForwardInboundParams struct {
	// To has up to 50 addresses.
	To []string `json:"to"`
	// From is an address on a verified domain. Empty: the address that received the email, under
	// its sender's name.
	From string `json:"from,omitempty"`
	// IdempotencyKey is sent as the Idempotency-Key header.
	IdempotencyKey string `json:"-"`
}

// ForwardingRule sends the emails received at an address, or at a whole inbound domain, on to
// other addresses. A rule with conditions takes only emails that meet both; one without takes those
// that no other rule of the recipient took.
type ForwardingRule struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	DomainID    string `json:"domain_id"`
	// Recipient is an address, or *@reply.acme.com for every address there without a rule of its own.
	Recipient string `json:"recipient"`
	// FromContains must be in the sender's name or address, in any case. Empty: any sender.
	FromContains string `json:"from_contains"`
	// SubjectContains must be in the subject, in any case. Empty: any subject.
	SubjectContains string `json:"subject_contains"`
	// HeaderName is another header the email must have, with HeaderContains in one of its values, in
	// any case. Empty: none.
	HeaderName     string `json:"header_name"`
	HeaderContains string `json:"header_contains"`
	// Regex reads the three texts as regular expressions.
	Regex     bool     `json:"regex"`
	ForwardTo []string `json:"forward_to"`
	// WebhookID (wh_…) gets email.received for the emails the rule takes; nil without one.
	WebhookID *string `json:"webhook_id"`
	Enabled   bool    `json:"enabled"`
	// Receiving is false when the recipient is no longer on an inbound domain.
	Receiving bool      `json:"receiving"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateForwardingRuleParams is the body of ForwardingRules.Create.
type CreateForwardingRuleParams struct {
	Recipient string `json:"recipient"`
	// FromContains and SubjectContains limit the rule to emails whose sender's name or address, and
	// whose subject, contain them, in any case.
	FromContains    string `json:"from_contains,omitempty"`
	SubjectContains string `json:"subject_contains,omitempty"`
	// HeaderName, such as List-Id, limits the rule to emails with that header, and HeaderContains to
	// those with the text in one of its values, in any case.
	HeaderName     string `json:"header_name,omitempty"`
	HeaderContains string `json:"header_contains,omitempty"`
	// Regex reads the three texts as regular expressions (RE2), in any case.
	Regex bool `json:"regex,omitempty"`
	// ForwardTo has up to 5 addresses; each gets its own copy. A rule needs them, a WebhookID, or both.
	ForwardTo []string `json:"forward_to,omitempty"`
	// WebhookID is a webhook that gets email.received for the emails the rule takes, whichever events
	// it is subscribed to.
	WebhookID string `json:"webhook_id,omitempty"`
	// Enabled is true when nil.
	Enabled *bool `json:"enabled,omitempty"`
}

// UpdateForwardingRuleParams changes the fields that are set.
type UpdateForwardingRuleParams struct {
	// FromContains and SubjectContains remove the condition when they point to "".
	FromContains    *string `json:"from_contains,omitempty"`
	SubjectContains *string `json:"subject_contains,omitempty"`
	// HeaderName and HeaderContains remove the condition when both point to "".
	HeaderName     *string  `json:"header_name,omitempty"`
	HeaderContains *string  `json:"header_contains,omitempty"`
	Regex          *bool    `json:"regex,omitempty"`
	ForwardTo      []string `json:"forward_to,omitempty"`
	// WebhookID replaces the rule's webhook; json.RawMessage("null") removes it.
	WebhookID json.RawMessage `json:"webhook_id,omitempty"`
	Enabled   *bool           `json:"enabled,omitempty"`
}

// ListInboundParams filters GET /v1/inbound.
type ListInboundParams struct {
	Limit  int
	Offset int
	// Q searches the subject, sender and recipient.
	Q string
}

// Webhooks

// Webhook is an endpoint Postilon posts events to.
type Webhook struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	URL         string `json:"url"`
	Description string `json:"description"`
	// SigningSecret (whsec_…) is the key for VerifyWebhookSignature.
	SigningSecret string `json:"signing_secret"`
	// SubscribedEvents lists event types, or "*" for every type, including those added later.
	SubscribedEvents []string `json:"subscribed_events"`
	IsActive         bool     `json:"is_active"`
	// Batch is whether events are collected for a few seconds and sent as an array of up to 100
	// in one request.
	Batch bool `json:"batch"`
	// HeaderNames are the names of the headers you add to its requests, sorted. Their values are not
	// shown again.
	HeaderNames []string `json:"header_names"`
	// Streams are the streams whose email events it gets; empty for every stream.
	Streams []string `json:"streams"`
	// OldSecretExpiresAt is until when requests are signed with the old secret too, after RotateSecret;
	// nil otherwise.
	OldSecretExpiresAt *time.Time `json:"old_secret_expires_at,omitempty"`
	// FailingSince is when the endpoint's current run of failed deliveries began; nil after a
	// 2xx. Postilon turns it off after three days.
	FailingSince *time.Time `json:"failing_since,omitempty"`
	// DisabledReason says why Postilon turned the endpoint off; empty while it is on or when a
	// member turned it off.
	DisabledReason string    `json:"disabled_reason,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// CreateWebhookParams is the body of POST /v1/webhooks.
type CreateWebhookParams struct {
	// URL must use HTTPS and be reachable from the internet.
	URL         string `json:"url"`
	Description string `json:"description,omitempty"`
	// SubscribedEvents, such as email.bounced or inbox.email.received; leave empty to receive
	// every type there is now, or list "*" to also receive those added later.
	SubscribedEvents []string `json:"subscribed_events,omitempty"`
	// Batch collects events for up to 5 seconds and posts an array of up to 100 events
	// ([]WebhookEvent) in one request.
	Batch bool `json:"batch,omitempty"`
	// Headers are up to 10 headers for every request to the endpoint, such as DD-API-KEY. They are
	// kept encrypted.
	Headers map[string]string `json:"headers,omitempty"`
	// Streams gets the events of email in these streams only; empty is every stream. Events about
	// anything else are not affected.
	Streams []string `json:"streams,omitempty"`
}

// UpdateWebhookParams changes a webhook. Nil and empty fields are left as they are.
type UpdateWebhookParams struct {
	URL              *string  `json:"url,omitempty"`
	Description      *string  `json:"description,omitempty"`
	SubscribedEvents []string `json:"subscribed_events,omitempty"`
	IsActive         *bool    `json:"is_active,omitempty"`
	Batch            *bool    `json:"batch,omitempty"`
	// Headers are added or replaced by name; nil removes one, and the others stay. A URL with another
	// host needs every value again.
	Headers map[string]*string `json:"headers,omitempty"`
	// Streams replaces the streams it gets email events of; a pointer to an empty list is every stream.
	Streams *[]string `json:"streams,omitempty"`
}

// RotateWebhookSecretParams is the body of POST /v1/webhooks/{id}/rotate-secret.
type RotateWebhookSecretParams struct {
	// KeepOldHours is how long the old secret signs too, from 0 to 24; nil means 24.
	KeepOldHours *int `json:"keep_old_hours,omitempty"`
}

// WebhookDelivery is one attempt to deliver an event, retried until it succeeds or fails.
type WebhookDelivery struct {
	ID          string `json:"id"`
	WebhookID   string `json:"webhook_id"`
	WorkspaceID string `json:"workspace_id"`
	URL         string `json:"url"`
	EventType   string `json:"event_type"`
	// Payload is the event's JSON. An endpoint with Batch got it in an array with others.
	Payload        string `json:"payload"`
	Signature      string `json:"signature"`
	ResponseStatus int    `json:"response_status"`
	AttemptCount   int    `json:"attempt_count"`
	// Status is pending, delivered or failed.
	Status        string     `json:"status"`
	NextAttemptAt *time.Time `json:"next_attempt_at,omitempty"`
	LastError     string     `json:"last_error,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

// ListWebhookDeliveriesParams filters GET /v1/webhooks/deliveries.
type ListWebhookDeliveriesParams struct {
	Limit  int
	Offset int
	// WebhookID keeps the deliveries of one endpoint.
	WebhookID string
	// Status keeps the deliveries that are pending, delivered or failed.
	Status string
}

// WebhookEvent is the JSON body Postilon posts to a webhook endpoint; one with Batch gets an
// array of them. Decode Data by Type:
// EmailEventData for email.sent, email.delivered and the other email events,
// InboundEventData for email.received, Contact for contact.*, Domain for domain.*, Suppression
// for suppression.* (each as it was, for a deletion), CreditsLowEventData for credits.low,
// QuotaLowEventData for quota.low, InboxEventData for the inbox.* events, and TestEventData for
// webhook.test.
type WebhookEvent struct {
	ID          string          `json:"id"`
	Type        string          `json:"type"`
	CreatedAt   time.Time       `json:"created_at"`
	WorkspaceID string          `json:"workspace_id"`
	Data        json.RawMessage `json:"data"`
}

// EmailEventData is the Data of an email event.
type EmailEventData struct {
	EmailID   string            `json:"email_id"`
	From      string            `json:"from"`
	To        []string          `json:"to"`
	Subject   string            `json:"subject"`
	Recipient string            `json:"recipient"`
	Status    string            `json:"status"`
	Metadata  map[string]string `json:"metadata"`
	Tags      []Tag             `json:"tags"`
	Stream    string            `json:"stream"`
}

// CreditsLowEventData is the Data of credits.low: the credits fell below the alert level set in the
// dashboard, or ran out.
type CreditsLowEventData struct {
	CreditBalance int `json:"credit_balance"`
	// AutoRechargeLimited: auto-recharge is on but reached its monthly limit.
	AutoRechargeLimited bool `json:"auto_recharge_limited"`
}

// QuotaLowEventData is the Data of quota.low: 80% of the plan's emails this month are used, or all.
type QuotaLowEventData struct {
	// Plan is free, or a paid plan such as pro_30k.
	Plan     string    `json:"plan"`
	Emails   int       `json:"emails"`
	Used     int       `json:"used"`
	ResetsAt time.Time `json:"resets_at"`
	// CreditBalance is the credits left for emails beyond the plan.
	CreditBalance int `json:"credit_balance"`
}

// InboundEventData is the Data of email.received.
type InboundEventData struct {
	InboundID string   `json:"inbound_id"`
	From      string   `json:"from"`
	To        []string `json:"to"`
	Cc        []string `json:"cc"`
	ReplyTo   string   `json:"reply_to"`
	Recipient string   `json:"recipient"`
	Subject   string   `json:"subject"`
	MessageID string   `json:"message_id"`
	InReplyTo string   `json:"in_reply_to"`
	// InReplyToEmailID is your email this one answers, when Postilon sent it.
	InReplyToEmailID string `json:"in_reply_to_email_id,omitempty"`
	// Text and HTML are empty, with BodyTruncated, when together they exceed 256 KB.
	Text          string              `json:"text"`
	HTML          string              `json:"html"`
	BodyTruncated bool                `json:"body_truncated"`
	Attachments   []InboundAttachment `json:"attachments"`
	Auth          InboundAuth         `json:"auth"`
	Spam          bool                `json:"spam"`
	ReceivedAt    time.Time           `json:"received_at"`
}

// InboundAuth holds the SPF, DKIM and DMARC results of a received email.
type InboundAuth struct {
	SPF   string `json:"spf"`
	DKIM  string `json:"dkim"`
	DMARC string `json:"dmarc"`
}

// InboxEventData is the Data of an inbox event: inbox.created, inbox.updated, inbox.deleted,
// inbox.thread.created, inbox.email.received, inbox.email.sent, inbox.thread.folder.updated,
// inbox.thread.read.updated, inbox.thread.labels.updated, inbox.thread.assigned,
// inbox.thread.unassigned, inbox.draft.created, inbox.draft.updated, inbox.draft.deleted or
// inbox.draft.sent. Each has Source and InboxID; the other fields are set by the events they concern.
type InboxEventData struct {
	// Source is api, dashboard, or system for mail received and sent.
	Source  string `json:"source"`
	InboxID string `json:"inbox_id"`
	// Inbox is set by inbox.created and inbox.updated.
	Inbox *Inbox `json:"inbox,omitempty"`
	// ThreadID and Thread, the thread as Inboxes.GetThread returns it right after the change, are
	// set by the thread and message events, and by those of a reply's draft.
	ThreadID string       `json:"thread_id,omitempty"`
	Thread   *InboxThread `json:"thread,omitempty"`
	// EmailID and Email are set by inbox.thread.created, inbox.email.received and inbox.email.sent.
	EmailID string           `json:"email_id,omitempty"`
	Email   *InboxEventEmail `json:"email,omitempty"`
	// From and To are the folders of inbox.thread.folder.updated.
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
	// Read is set by inbox.thread.read.updated.
	Read *bool `json:"read,omitempty"`
	// Added and Removed are the labels of inbox.thread.labels.updated.
	Added   []InboxLabel `json:"added,omitempty"`
	Removed []InboxLabel `json:"removed,omitempty"`
	// AssigneeEmail and AssignedByEmail, empty for an API key, are set by inbox.thread.assigned.
	AssigneeEmail   string `json:"assignee_email,omitempty"`
	AssignedByEmail string `json:"assigned_by_email,omitempty"`
	// PreviousAssigneeEmail is set by inbox.thread.unassigned, and by inbox.thread.assigned when
	// someone else had the thread.
	PreviousAssigneeEmail string `json:"previous_assignee_email,omitempty"`
	// DraftID is set by the draft events, and Draft, without its HTML and text, by all of them but
	// inbox.draft.deleted. inbox.draft.sent also sets EmailID.
	DraftID string           `json:"draft_id,omitempty"`
	Draft   *InboxEventDraft `json:"draft,omitempty"`
}

// InboxEventDraft is a draft as an inbox event carries it, without its HTML and text: read them with
// Inboxes.GetDraft.
type InboxEventDraft struct {
	ID             string    `json:"id"`
	Type           string    `json:"type"`
	ThreadID       *string   `json:"thread_id"`
	ReplyToEmailID *string   `json:"reply_to_email_id"`
	ReplyAll       bool      `json:"reply_all"`
	To             []string  `json:"to"`
	Cc             []string  `json:"cc"`
	Bcc            []string  `json:"bcc"`
	Subject        string    `json:"subject"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// InboxEventEmail is a thread's message as an inbox event carries it, without its HTML and text:
// read them with Inboxes.GetThreadEmail.
type InboxEventEmail struct {
	ID string `json:"id"`
	// Direction is inbound or outbound.
	Direction string   `json:"direction"`
	From      string   `json:"from"`
	To        []string `json:"to"`
	Cc        []string `json:"cc"`
	Bcc       []string `json:"bcc"`
	ReplyTo   []string `json:"reply_to"`
	Subject   string   `json:"subject"`
	// MessageID is empty for a sent email until Amazon SES has accepted it.
	MessageID   string            `json:"message_id"`
	Attachments []InboxAttachment `json:"attachments"`
	Read        bool              `json:"read"`
	ReceivedAt  time.Time         `json:"received_at"`
}

// TestEventData is the Data of webhook.test, sent by Webhooks.Test.
type TestEventData struct {
	Message string `json:"message"`
	Status  string `json:"status"`
}

// Inboxes

// Inbox is an address on an inbound domain whose mail is kept in threads.
type Inbox struct {
	Object       string `json:"object"`
	ID           string `json:"id"`
	DomainID     string `json:"domain_id"`
	EmailAddress string `json:"email_address"`
	Name         string `json:"name"`
	// FromName is the name recipients see on email the inbox sends.
	FromName string `json:"from_name"`
	// Receiving is false when the address is no longer on the domain's inbound domain.
	Receiving bool `json:"receiving"`
	// Unread is the number of threads in the inbox folder with an unread message.
	Unread       int        `json:"unread"`
	LastReceived *time.Time `json:"last_received"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// CreateInboxParams is the body of POST /v1/inboxes.
type CreateInboxParams struct {
	// EmailAddress must be on one of the workspace's inbound domains.
	EmailAddress string `json:"email_address"`
	// Name defaults to the address.
	Name     string `json:"name,omitempty"`
	FromName string `json:"from_name,omitempty"`
}

// UpdateInboxParams changes an inbox. Nil fields are left as they are; "" removes FromName.
type UpdateInboxParams struct {
	Name     *string `json:"name,omitempty"`
	FromName *string `json:"from_name,omitempty"`
}

// InboxLabel sorts an inbox's threads.
type InboxLabel struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Color is #RRGGBB.
	Color     string    `json:"color"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateLabelParams is the body of POST /v1/inboxes/{inbox_id}/labels.
type CreateLabelParams struct {
	Name string `json:"name"`
	// Color is #RRGGBB, picked for you when empty.
	Color string `json:"color,omitempty"`
}

// UpdateLabelParams changes a label. Nil fields are left as they are.
type UpdateLabelParams struct {
	Name  *string `json:"name,omitempty"`
	Color *string `json:"color,omitempty"`
}

// InboxThread is a conversation in an inbox. From, To, HasAttachment, Snippet and ReceivedAt come
// from its latest message.
type InboxThread struct {
	Object  string `json:"object"`
	ID      string `json:"id"`
	InboxID string `json:"inbox_id"`
	Subject string `json:"subject"`
	// Folder is inbox, sent, archive, spam or trash.
	Folder string       `json:"folder"`
	Labels []InboxLabel `json:"labels"`
	Read   bool         `json:"read"`
	// AssigneeEmail is the member the thread is assigned to; nil for nobody.
	AssigneeEmail *string   `json:"assignee_email"`
	From          string    `json:"from"`
	To            []string  `json:"to"`
	EmailCount    int       `json:"email_count"`
	UnreadCount   int       `json:"unread_count"`
	HasAttachment bool      `json:"has_attachment"`
	Snippet       string    `json:"snippet"`
	ReceivedAt    time.Time `json:"received_at"`
	CreatedAt     time.Time `json:"created_at"`
}

// ListThreadsParams filters GET /v1/inboxes/{inbox_id}/threads. Limit defaults to 50 (at most 100).
type ListThreadsParams struct {
	Limit  int
	Offset int
	// Folders are inbox, sent, archive, spam or trash; empty means inbox, or inbox, archive and
	// sent with Labels.
	Folders []string
	// Labels keeps threads with any of these labels (lbl_…).
	Labels []string
	// Read keeps read (true) or unread (false) threads.
	Read *bool
	// Assignee is a member's email address, or none for the threads assigned to nobody.
	Assignee string
	Q        string
}

// UpdateThreadParams changes a thread. Nil and empty fields are left as they are.
type UpdateThreadParams struct {
	Read *bool `json:"read,omitempty"`
	// Folder is inbox, archive, spam or trash.
	Folder string `json:"folder,omitempty"`
	// AssigneeEmail is the email address of an active member; "" assigns the thread to nobody.
	AssigneeEmail *string `json:"assignee_email,omitempty"`
}

// InboxAttachment describes an attachment of a thread's message. Download a received one with
// Inbound.Attachment(ctx, message ID, Index).
type InboxAttachment struct {
	Index       int    `json:"index"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Size        int    `json:"size,omitempty"`
	// DownloadURL downloads a received file without an API key until ExpiresAt; only in webhook events.
	DownloadURL string     `json:"download_url,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

// InboxMessage is a message of a thread: received (inb_…) or sent by the inbox (msg_…).
type InboxMessage struct {
	ID       string `json:"id"`
	ThreadID string `json:"thread_id"`
	// Direction is inbound or outbound.
	Direction   string            `json:"direction"`
	From        string            `json:"from"`
	To          []string          `json:"to"`
	Cc          []string          `json:"cc"`
	Bcc         []string          `json:"bcc"`
	ReplyTo     []string          `json:"reply_to"`
	Subject     string            `json:"subject"`
	MessageID   string            `json:"message_id"`
	HTML        string            `json:"html"`
	Text        string            `json:"text"`
	Attachments []InboxAttachment `json:"attachments"`
	Read        bool              `json:"read"`
	// ForwardedEmailID is the message of the thread that a sent one forwards.
	ForwardedEmailID string `json:"forwarded_email_id,omitempty"`
	// Status is a sent message's delivery status, such as delivered.
	Status          string     `json:"status,omitempty"`
	ContentPurgedAt *time.Time `json:"content_purged_at,omitempty"`
	ReceivedAt      time.Time  `json:"received_at"`
}

// SendInboxEmailParams is the body of POST /v1/inboxes/{inbox_id}/emails.
type SendInboxEmailParams struct {
	To          []string     `json:"to"`
	Cc          []string     `json:"cc,omitempty"`
	Bcc         []string     `json:"bcc,omitempty"`
	Subject     string       `json:"subject"`
	HTML        string       `json:"html,omitempty"`
	Text        string       `json:"text,omitempty"`
	Attachments []Attachment `json:"attachments,omitempty"`

	// IdempotencyKey is sent as the Idempotency-Key header, as for SendEmailParams.
	IdempotencyKey string `json:"-"`
}

// ReplyParams is the body of POST …/threads/{thread_id}/emails/{email_id}/reply. The subject
// defaults to Re: and the thread's.
type ReplyParams struct {
	Subject string   `json:"subject,omitempty"`
	HTML    string   `json:"html,omitempty"`
	Text    string   `json:"text,omitempty"`
	Cc      []string `json:"cc,omitempty"`
	Bcc     []string `json:"bcc,omitempty"`
	// ReplyAll also copies the message's other recipients.
	ReplyAll    bool         `json:"reply_all,omitempty"`
	Attachments []Attachment `json:"attachments,omitempty"`

	// IdempotencyKey is sent as the Idempotency-Key header, as for SendEmailParams.
	IdempotencyKey string `json:"-"`
}

// ForwardParams is the body of POST …/threads/{thread_id}/emails/{email_id}/forward. The subject
// defaults to Fwd: and the message's.
type ForwardParams struct {
	To      []string `json:"to"`
	Cc      []string `json:"cc,omitempty"`
	Bcc     []string `json:"bcc,omitempty"`
	Subject string   `json:"subject,omitempty"`
	// HTML and Text are a note above the forwarded message.
	HTML string `json:"html,omitempty"`
	Text string `json:"text,omitempty"`
	// Attachments are files besides those of the message, which are always sent.
	Attachments []Attachment `json:"attachments,omitempty"`

	// IdempotencyKey is sent as the Idempotency-Key header, as for SendEmailParams.
	IdempotencyKey string `json:"-"`
}

// InboxDraft is an email the inbox has not sent yet (drf_…). Every member of the workspace sees it.
type InboxDraft struct {
	Object  string `json:"object"`
	ID      string `json:"id"`
	InboxID string `json:"inbox_id"`
	// Type is reply, an answer to ReplyToEmailID in ThreadID, or standalone, which starts a thread.
	Type           string  `json:"type"`
	ThreadID       *string `json:"thread_id"`
	ReplyToEmailID *string `json:"reply_to_email_id"`
	// ReplyAll also sends a reply to the message's other recipients.
	ReplyAll bool     `json:"reply_all"`
	To       []string `json:"to"`
	Cc       []string `json:"cc"`
	Bcc      []string `json:"bcc"`
	Subject  string   `json:"subject"`
	HTML     string   `json:"html"`
	Text     string   `json:"text"`
	// Attachments are listed without their content.
	Attachments []DraftAttachment `json:"attachments"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	// UpdatedByEmail is the member who changed it last; nil for an API key.
	UpdatedByEmail *string `json:"updated_by_email"`
}

// DraftAttachment is a file attached to a draft.
type DraftAttachment struct {
	ID          string `json:"id"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	SizeBytes   int    `json:"size_bytes"`
	// ContentID is set on an inline image, which the draft's HTML shows as cid:<ContentID>.
	ContentID string `json:"content_id,omitempty"`
}

// AddDraftAttachmentParams is the body of POST /v1/inboxes/{inbox_id}/drafts/{draft_id}/attachments.
type AddDraftAttachmentParams struct {
	Filename string `json:"filename"`
	// Content is sent in Base64.
	Content []byte `json:"content"`
	// ContentType defaults to application/octet-stream.
	ContentType string `json:"content_type,omitempty"`
	// ContentID makes it an inline image that the draft's HTML shows as cid:<ContentID>.
	ContentID string `json:"content_id,omitempty"`
}

// ListDraftsParams filters GET /v1/inboxes/{inbox_id}/drafts. Limit defaults to 50 (at most 100).
type ListDraftsParams struct {
	Limit  int
	Offset int
	// ThreadID keeps the drafts that answer messages of this thread.
	ThreadID string
}

// CreateDraftParams is the body of POST /v1/inboxes/{inbox_id}/drafts. Addresses are checked when the
// draft is sent.
type CreateDraftParams struct {
	// ThreadID and ReplyToEmailID name the message the draft answers; leave both empty for a new email.
	ThreadID       string `json:"thread_id,omitempty"`
	ReplyToEmailID string `json:"reply_to_email_id,omitempty"`
	// To defaults to whom a reply goes to.
	To      []string `json:"to,omitempty"`
	Cc      []string `json:"cc,omitempty"`
	Bcc     []string `json:"bcc,omitempty"`
	Subject string   `json:"subject,omitempty"`
	HTML    string   `json:"html,omitempty"`
	Text    string   `json:"text,omitempty"`
	// ReplyAll is only for a reply.
	ReplyAll bool `json:"reply_all,omitempty"`
}

// UpdateDraftParams changes a draft. Nil fields are left as they are; giving HTML or Text replaces
// both.
type UpdateDraftParams struct {
	To       *[]string `json:"to,omitempty"`
	Cc       *[]string `json:"cc,omitempty"`
	Bcc      *[]string `json:"bcc,omitempty"`
	Subject  *string   `json:"subject,omitempty"`
	HTML     *string   `json:"html,omitempty"`
	Text     *string   `json:"text,omitempty"`
	ReplyAll *bool     `json:"reply_all,omitempty"`
	// ExpectedUpdatedAt is the draft's UpdatedAt as you last read it: when it was changed after that,
	// nothing is saved and the error's code is draft_changed.
	ExpectedUpdatedAt *time.Time `json:"expected_updated_at,omitempty"`
}

// InboxEmailResponse is the answer to Inboxes.SendEmail, Reply, Forward and SendDraft.
type InboxEmailResponse struct {
	SendEmailResponse
	ThreadID string `json:"thread_id"`
}

// Audience

// Contact is one email address in the Audience.
type Contact struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	// Language is a language tag such as id or pt-BR, which chooses the translation of a broadcast or
	// automation email; empty when not known.
	Language string `json:"language"`
	// Unsubscribed stops every broadcast to the contact.
	Unsubscribed bool           `json:"unsubscribed"`
	Properties   map[string]any `json:"properties"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	// LastOpenedAt is when the contact last opened a broadcast or automation email, to the hour; opens
	// by the email app itself don't count. LastClickedAt is when it last clicked in one.
	LastOpenedAt  *time.Time `json:"last_opened_at"`
	LastClickedAt *time.Time `json:"last_clicked_at"`
}

// SegmentRef names a segment to add a contact to.
type SegmentRef struct {
	ID string `json:"id"`
}

// TopicSubscription is a contact's choice for a topic.
type TopicSubscription struct {
	ID string `json:"id"`
	// Subscription is opt_in or opt_out.
	Subscription string `json:"subscription"`
}

// CreateContactParams is the body of POST /v1/contacts.
type CreateContactParams struct {
	Email     string `json:"email"`
	FirstName string `json:"first_name,omitempty"`
	LastName  string `json:"last_name,omitempty"`
	// Language is a language tag such as id or pt-BR.
	Language     string `json:"language,omitempty"`
	Unsubscribed bool   `json:"unsubscribed,omitempty"`
	// Properties are values of the workspace's contact properties, such as {"plan": "pro"}.
	Properties map[string]any      `json:"properties,omitempty"`
	Segments   []SegmentRef        `json:"segments,omitempty"`
	Topics     []TopicSubscription `json:"topics,omitempty"`
	// Consent is how the person agreed, kept in the contact's consent records (ListConsents).
	Consent *Consent `json:"consent,omitempty"`
}

// UpdateContactParams changes a contact. Nil and empty fields are left as they are.
type UpdateContactParams struct {
	FirstName *string `json:"first_name,omitempty"`
	LastName  *string `json:"last_name,omitempty"`
	// Language is a language tag such as id or pt-BR; empty removes it.
	Language     *string `json:"language,omitempty"`
	Unsubscribed *bool   `json:"unsubscribed,omitempty"`
	// Properties are merged into the contact's; a nil value removes one.
	Properties map[string]any      `json:"properties,omitempty"`
	Segments   []SegmentRef        `json:"segments,omitempty"`
	Topics     []TopicSubscription `json:"topics,omitempty"`
	// Consent is how the person agreed, kept in the contact's consent records (ListConsents).
	Consent *Consent `json:"consent,omitempty"`
}

// ListContactsParams filters GET /v1/contacts.
type ListContactsParams struct {
	Limit  int
	Offset int
	// Q searches the address and names.
	Q string
	// SegmentID keeps one segment's contacts.
	SegmentID string
}

// ContactTopic is a contact's subscription to a topic: its own choice, else the topic's default.
type ContactTopic struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	Subscription string `json:"subscription"`
}

// Consent is what you know about how a contact agreed to your email: set Place, Text or both.
type Consent struct {
	// Place is where the person agreed, such as "Checkout page": at most 200 characters.
	Place string `json:"place,omitempty"`
	// Text is the words they agreed to: at most 2,000 characters.
	Text string `json:"text,omitempty"`
	// GivenAt is when, if not now.
	GivenAt *time.Time `json:"given_at,omitempty"`
}

// ContactConsent is one change of a contact's subscriptions: how it came to get your marketing
// email, or stopped.
type ContactConsent struct {
	Subscription string `json:"subscription"` // opt_in or opt_out
	// TopicID and TopicName are the topic, with its name at the time; nil for marketing email as a
	// whole (Contact.Unsubscribed).
	TopicID   *string `json:"topic_id"`
	TopicName *string `json:"topic_name"`
	// Source is what made the change: api, dashboard, import, form, form_confirmed (double opt-in),
	// automation, preference_page, unsubscribe_page or one_click (the mail app's unsubscribe button).
	Source string `json:"source"`
	// SourceID is the ID of the API key, user, import, form, automation or email.
	SourceID string `json:"source_id,omitempty"`
	// Consent is as given with the request; nil without one.
	Consent   *Consent  `json:"consent,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// ImportColumnMap names the CSV column of each field. Properties maps a property key to a column.
type ImportColumnMap struct {
	Email        string            `json:"email"`
	FirstName    string            `json:"first_name,omitempty"`
	LastName     string            `json:"last_name,omitempty"`
	Language     string            `json:"language,omitempty"`
	Unsubscribed string            `json:"unsubscribed,omitempty"`
	Properties   map[string]string `json:"properties,omitempty"`
}

// ImportContactsParams is a CSV import, sent as multipart/form-data.
type ImportContactsParams struct {
	// Filename defaults to contacts.csv.
	Filename string
	// Content is the CSV file, with a header row; up to 20 MB.
	Content []byte
	// ColumnMap names the columns to read. Without it, columns named email, first_name,
	// last_name, language, unsubscribed or a property key are read.
	ColumnMap *ImportColumnMap
	// OnConflict is upsert (update existing contacts, the default) or skip.
	OnConflict string
	Segments   []SegmentRef
	Topics     []TopicSubscription
}

// ContactImport is the result of a CSV import.
type ContactImport struct {
	ID       string `json:"id"`
	Filename string `json:"filename"`
	Status   string `json:"status"`
	Rows     int    `json:"rows"`
	Created  int    `json:"created"`
	Updated  int    `json:"updated"`
	// Skipped counts repeats, and existing contacts with OnConflict skip.
	Skipped int `json:"skipped"`
	// Invalid counts rows without a valid address or with a value of the wrong type.
	Invalid int `json:"invalid"`
	// Suppressed counts addresses that bounced, complained or unsubscribed.
	Suppressed int       `json:"suppressed"`
	CreatedAt  time.Time `json:"created_at"`
}

// ContactProperty is a field contacts can carry.
type ContactProperty struct {
	ID  string `json:"id"`
	Key string `json:"key"`
	// Type is string, number or boolean.
	Type string `json:"type"`
	// FallbackValue is used in broadcasts when a contact has no value; nil for none.
	FallbackValue any       `json:"fallback_value"`
	CreatedAt     time.Time `json:"created_at"`
}

// CreateContactPropertyParams is the body of POST /v1/contact-properties.
type CreateContactPropertyParams struct {
	// Key is 1 to 50 letters, digits or underscores.
	Key  string `json:"key"`
	Type string `json:"type"`
	// FallbackValue must be of Type.
	FallbackValue any `json:"fallback_value,omitempty"`
}

// UpdateContactPropertyParams is the body of PATCH /v1/contact-properties/{id}. A nil
// FallbackValue removes it.
type UpdateContactPropertyParams struct {
	FallbackValue any `json:"fallback_value"`
}

// Segment groups contacts to choose a broadcast's recipients.
type Segment struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	ContactCount int       `json:"contact_count"`
	CreatedAt    time.Time `json:"created_at"`
	// Conditions are those of a dynamic segment; nil for one filled by hand.
	Conditions *SegmentConditions `json:"conditions"`
}

// SegmentConditions chooses who is in a dynamic segment: one rule, or all ("and") or any ("or") of
// up to 20, nested at most 3 deep.
type SegmentConditions struct {
	// Type is rule, and or or.
	Type string `json:"type"`
	// Field is contact.email, contact.first_name, contact.last_name, contact.unsubscribed,
	// contact.created_at, contact.last_opened_at, contact.last_clicked_at, contact.properties.<key>,
	// topic.<topic_id> (true when the contact receives it), segment.<segment_id> (true when the
	// contact is in that segment, one filled by hand) or broadcast.<broadcast_id>.
	Field string `json:"field,omitempty"`
	// Operator is eq, neq, gt, gte, lt, lte, contains, starts_with, ends_with, exists or is_empty, or
	// for contact.created_at within_days or older_than_days, or for contact.last_opened_at and
	// contact.last_clicked_at within_days, not_within_days (never counts too), exists or is_empty, or
	// for a broadcast received, opened, not_opened, clicked or not_clicked; the two with not are
	// contacts who did receive it.
	Operator string `json:"operator,omitempty"`
	// Value has the field's type; it is a number of days for the fields about time. A broadcast's
	// operators take none.
	Value any                 `json:"value,omitempty"`
	Rules []SegmentConditions `json:"rules,omitempty"`
}

// SegmentParams is the body of POST /v1/segments and PATCH /v1/segments/{id}. An update changes only
// the fields that are set.
type SegmentParams struct {
	Name string `json:"name,omitempty"`
	// Conditions make a new segment dynamic, or replace a dynamic segment's; a segment filled by hand
	// takes none.
	Conditions *SegmentConditions `json:"conditions,omitempty"`
}

// Topic is a kind of email contacts subscribe to or leave.
type Topic struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// DefaultSubscription is opt_in or opt_out.
	DefaultSubscription string `json:"default_subscription"`
	// Visibility is public (on every contact's preference page) or private.
	Visibility string    `json:"visibility"`
	CreatedAt  time.Time `json:"created_at"`
}

// CreateTopicParams is the body of POST /v1/topics.
type CreateTopicParams struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// DefaultSubscription is opt_in or opt_out; it cannot change later.
	DefaultSubscription string `json:"default_subscription"`
	// Visibility defaults to private.
	Visibility string `json:"visibility,omitempty"`
}

// UpdateTopicParams changes a topic. Nil and empty fields are left as they are.
type UpdateTopicParams struct {
	Name        string  `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Visibility  string  `json:"visibility,omitempty"`
}

// Form is a public page, and an address for your own HTML form, that adds people to the Audience.
type Form struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Status is active or paused; a paused form takes no signups.
	Status         string      `json:"status"`
	Title          string      `json:"title"`
	Description    string      `json:"description"`
	Fields         []FormField `json:"fields"`
	ButtonLabel    string      `json:"button_label"`
	SuccessMessage string      `json:"success_message"`
	// RedirectURL is where people go after signing up, or after confirming; empty for the message.
	RedirectURL string   `json:"redirect_url"`
	SegmentIDs  []string `json:"segment_ids"`
	TopicIDs    []string `json:"topic_ids"`
	// DoubleOptIn: people must confirm from an email before they become a contact.
	DoubleOptIn bool `json:"double_opt_in"`
	// CheckAddresses: temporary addresses, and domains that cannot receive email, are refused.
	CheckAddresses bool          `json:"check_addresses"`
	Turnstile      FormTurnstile `json:"turnstile"`
	// Domain is the domain whose tracking subdomain the form is on; empty for Postilon's address.
	Domain       string           `json:"domain"`
	Confirmation FormConfirmation `json:"confirmation"`
	Page         FormPage         `json:"page"`
	// URL is the form's page, which also takes its signups.
	URL string `json:"url"`
	// Signups counts the people who signed up; with double opt-in, those who confirmed.
	Signups int `json:"signups"`
	// Pending counts the signups that wait for their confirmation; they are deleted after 7 days.
	Pending   int       `json:"pending"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// FormField is one input of a form.
type FormField struct {
	// Key is email (every form has it), first_name, last_name or a contact property's key.
	Key   string `json:"key"`
	Label string `json:"label,omitempty"`
	// Type is string, number or boolean; the API sets it.
	Type     string `json:"type,omitempty"`
	Required bool   `json:"required"`
}

// FormConfirmation is the email that asks someone to confirm, and what the form says meanwhile.
type FormConfirmation struct {
	// From is an address on a verified domain.
	From string `json:"from,omitempty"`
	// TemplateID is a published template, by ID or alias, to send instead of the texts below; it has
	// the link as {{confirm_url}}. Point to an empty string to use the texts again.
	TemplateID     *string `json:"template_id,omitempty"`
	Subject        string  `json:"subject,omitempty"`
	Text           string  `json:"text,omitempty"`
	ButtonLabel    string  `json:"button_label,omitempty"`
	PendingMessage string  `json:"pending_message,omitempty"`
}

// FormTurnstile is your own Cloudflare Turnstile widget, as the form's captcha. SecretKey is only sent,
// never returned.
type FormTurnstile struct {
	SiteKey   string `json:"site_key"`
	SecretKey string `json:"secret_key,omitempty"`
}

// FormPage is what surrounds the form on its page: a landing page once it has an image or a section.
type FormPage struct {
	// ImageURL is shown next to the form, and in link previews.
	ImageURL string `json:"image_url"`
	// Sections are below the form, at most 20.
	Sections []FormPageSection `json:"sections"`
	// Links are at the foot of the page, at most 10.
	Links []FormPageLink `json:"links"`
	// MetaDescription is for search engines and link previews.
	MetaDescription string `json:"meta_description"`
	// Indexed: search engines may show the page; only on your own domain.
	Indexed bool `json:"indexed"`
}

// FormPageSection is a part of a landing page. Texts are plain, never HTML.
type FormPageSection struct {
	// Type is text, image, features, faq or quote.
	Type string `json:"type"`
	// Title of a quote is who said it.
	Title string `json:"title,omitempty"`
	// Text of an image is what it shows.
	Text     string `json:"text,omitempty"`
	ImageURL string `json:"image_url,omitempty"`
	// Items are those of features and faq, at most 20.
	Items []FormPageItem `json:"items,omitempty"`
}

// FormPageItem is one entry of a features or faq section.
type FormPageItem struct {
	Title string `json:"title"`
	Text  string `json:"text,omitempty"`
}

// FormPageLink is a link at the foot of a landing page.
type FormPageLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// FormPageParams changes only the fields that are set; Sections and Links each replace the whole list.
type FormPageParams struct {
	ImageURL        *string            `json:"image_url,omitempty"`
	Sections        *[]FormPageSection `json:"sections,omitempty"`
	Links           *[]FormPageLink    `json:"links,omitempty"`
	MetaDescription *string            `json:"meta_description,omitempty"`
	Indexed         *bool              `json:"indexed,omitempty"`
}

// FormParams is the body of POST /v1/forms, where Name is required, and PATCH /v1/forms/{id}. An
// update changes only the fields that are set.
type FormParams struct {
	Name           string  `json:"name,omitempty"`
	Status         string  `json:"status,omitempty"`
	Title          string  `json:"title,omitempty"`
	Description    *string `json:"description,omitempty"`
	ButtonLabel    string  `json:"button_label,omitempty"`
	SuccessMessage string  `json:"success_message,omitempty"`
	RedirectURL    *string `json:"redirect_url,omitempty"`
	// Fields, SegmentIDs and TopicIDs replace the whole list; point to an empty one to clear it.
	Fields     *[]FormField `json:"fields,omitempty"`
	SegmentIDs *[]string    `json:"segment_ids,omitempty"`
	TopicIDs   *[]string    `json:"topic_ids,omitempty"`
	// DoubleOptIn defaults to true, which needs Confirmation.From while the form is active.
	DoubleOptIn *bool `json:"double_opt_in,omitempty"`
	// CheckAddresses defaults to true.
	CheckAddresses *bool `json:"check_addresses,omitempty"`
	// Turnstile has both keys of the widget; an empty SiteKey turns the captcha off.
	Turnstile *FormTurnstile `json:"turnstile,omitempty"`
	// Domain is a domain of yours with an active tracking subdomain, to show the form there; point to an
	// empty string for Postilon's address.
	Domain       *string           `json:"domain,omitempty"`
	Confirmation *FormConfirmation `json:"confirmation,omitempty"`
	// Page is what surrounds the form on its page.
	Page *FormPageParams `json:"page,omitempty"`
}

// FormSubmission is the latest signup of an address with a form.
type FormSubmission struct {
	Email string `json:"email"`
	// Fields is what the person filled in, by field key.
	Fields map[string]any `json:"fields"`
	// Status is pending or confirmed.
	Status      string     `json:"status"`
	ContactID   string     `json:"contact_id"`
	SubmittedAt time.Time  `json:"submitted_at"`
	ConfirmedAt *time.Time `json:"confirmed_at"`
}

// ListFormSubmissionsParams filters Forms.ListSubmissions.
type ListFormSubmissionsParams struct {
	// Status is pending or confirmed; empty for both.
	Status string
	Limit  int
	Offset int
}

// MarketingUsage is the workspace's Marketing usage against its plan. A limit of -1 means none.
type MarketingUsage struct {
	Contacts      int `json:"contacts"`
	ContactsLimit int `json:"contacts_limit"`
	Segments      int `json:"segments"`
	SegmentsLimit int `json:"segments_limit"`
	Unsubscribed  int `json:"unsubscribed"`
	Properties    int `json:"properties"`
	Topics        int `json:"topics"`
	// EmailsThisMonth counts broadcast and automation emails this calendar month (UTC).
	EmailsThisMonth         int `json:"emails_this_month"`
	EmailsLimit             int `json:"emails_limit"`
	AutomationRunsThisMonth int `json:"automation_runs_this_month"`
	// CardSaved is whether a card is on file, which sending marketing email needs.
	CardSaved bool `json:"card_saved"`
	// Plan is free or a paid plan, such as contacts_5000.
	Plan string `json:"plan"`
	// Available is whether marketing email can be sent at all.
	Available bool `json:"available"`
}

// MarketingSettings holds the postal address every broadcast shows.
type MarketingSettings struct {
	PostalAddress string `json:"postal_address"`
	// ContactLimit is the most marketing emails, of all broadcasts and automations together, a
	// contact gets; nil for no limit.
	ContactLimit *ContactLimit `json:"contact_limit"`
}

// ContactLimit is at most Emails, 1 to 100, marketing emails to a contact within Days, 1 to 30.
type ContactLimit struct {
	Emails int `json:"emails"`
	Days   int `json:"days"`
}

// Broadcasts

// Broadcast is a marketing email to a segment.
type Broadcast struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	From        string `json:"from"`
	ReplyTo     string `json:"reply_to"`
	Subject     string `json:"subject"`
	PreviewText string `json:"preview_text"`
	SegmentID   string `json:"segment_id"`
	TopicID     string `json:"topic_id"`
	HTML        string `json:"html"`
	Text        string `json:"text"`
	// Design belongs to the dashboard's visual editor; null for HTML written by hand.
	Design json.RawMessage `json:"design"`
	// Status is draft, scheduled, sending, sent or canceled.
	Status string `json:"status"`
	// StatusReason says why a scheduled broadcast went back to draft unsent: card_required,
	// contacts_over_limit or marketing_limit_reached; empty otherwise. On a sent A/B test, it is why
	// the winner did not go to the rest of the segment.
	StatusReason string `json:"status_reason"`
	// ABTest is nil without an A/B test.
	ABTest *BroadcastABTest `json:"ab_test"`
	// Translations are the content in other languages.
	Translations []ContentTranslation `json:"translations"`
	// BestTime sends each contact's email at the hour they usually open email, within 24 hours of the start.
	BestTime    bool            `json:"best_time"`
	ScheduledAt *time.Time      `json:"scheduled_at"`
	SentAt      *time.Time      `json:"sent_at"`
	Recipients  int             `json:"recipients"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	Stats       *BroadcastStats `json:"stats,omitempty"`
	// Approval is nil unless the workspace requires approval of broadcasts, or the broadcast got it.
	Approval *BroadcastApproval `json:"approval"`
}

// BroadcastApproval is whether another Owner or Admin approved the broadcast in the dashboard; a change
// of it starts over.
type BroadcastApproval struct {
	// Status is needed, requested or approved; the broadcast can be sent once it is approved.
	Status string `json:"status"`
	// RequestedBy and ApprovedBy are email addresses, empty until then.
	RequestedBy string     `json:"requested_by"`
	RequestedAt *time.Time `json:"requested_at"`
	ApprovedBy  string     `json:"approved_by"`
	ApprovedAt  *time.Time `json:"approved_at"`
}

// BroadcastStats counts a sent broadcast's emails by outcome.
type BroadcastStats struct {
	Recipients int `json:"recipients"`
	Delivered  int `json:"delivered"`
	Opened     int `json:"opened"`
	// MachineOpened is how many of Opened were only loaded by the email app itself.
	MachineOpened int `json:"machine_opened"`
	Clicked       int `json:"clicked"`
	Bounced       int `json:"bounced"`
	Complained    int `json:"complained"`
	Unsubscribed  int `json:"unsubscribed"`
	Failed        int `json:"failed"`
	Canceled      int `json:"canceled"`
	// Limited is how many were not sent because the contact had already got as many marketing emails
	// as MarketingSettings.ContactLimit allows.
	Limited int `json:"limited"`
}

// ABVersion is what a version of an A/B test has of its own; an empty field is the same as version A's.
type ABVersion struct {
	// From is another sender, on a verified domain.
	From        string `json:"from,omitempty"`
	Subject     string `json:"subject,omitempty"`
	PreviewText string `json:"preview_text,omitempty"`
	// HTML and Text are its content, with an unsubscribe link; both empty is version A's.
	HTML string `json:"html,omitempty"`
	Text string `json:"text,omitempty"`
	// Design is the visual editor's design of HTML.
	Design json.RawMessage `json:"design,omitempty"`
}

// BroadcastABTest is version B of a broadcast, up to two more, and how they are tested: a sample of
// the segment gets version A (the broadcast's own sender, subject, preview text and content) or
// another version, in equal shares, and the best one goes to the rest.
type BroadcastABTest struct {
	// From is empty when it is the same as version A's.
	From        string `json:"from,omitempty"`
	Subject     string `json:"subject"`
	PreviewText string `json:"preview_text"`
	// HTML, Text and Design are empty when they are the same as version A's, and in Broadcasts.List.
	HTML   string          `json:"html"`
	Text   string          `json:"text"`
	Design json.RawMessage `json:"design"`
	// MoreVersions are versions C and D.
	MoreVersions  []ABVersion `json:"more_versions,omitempty"`
	SamplePercent int         `json:"sample_percent"`
	Metric        string      `json:"metric"`
	WaitHours     int         `json:"wait_hours"`
	// WinnerAt is when the winner is chosen, once the test is sent; the broadcast is sending until then.
	WinnerAt *time.Time `json:"winner_at"`
	// Winner is a, b, c or d once chosen.
	Winner string `json:"winner"`
	// Stats count the test's own emails; only Broadcasts.Get has them, and Result.
	Stats  *BroadcastABTestStats `json:"stats,omitempty"`
	Result *ABTestResult         `json:"result,omitempty"`
}

// BroadcastABTestStats counts the emails of each version in an A/B test; C and D are nil without
// these versions.
type BroadcastABTestStats struct {
	A BroadcastStats  `json:"a"`
	B BroadcastStats  `json:"b"`
	C *BroadcastStats `json:"c,omitempty"`
	D *BroadcastStats `json:"d,omitempty"`
}

// ABTestResult is which version leads an A/B test, and how sure that is.
type ABTestResult struct {
	// Leader is a, b, c or d.
	Leader string `json:"leader"`
	// Confidence is how unlikely it is that the lead is chance, in percent up to 99.9; nil while there
	// are too few emails to tell.
	Confidence *float64 `json:"confidence"`
	// Significant: the confidence is 95 or more.
	Significant bool `json:"significant"`
}

// ContentTranslation is a broadcast's, or an automation email's, content in another language. A
// contact gets the one in their language, else in the wider language (pt for pt-BR), else the main
// content. An empty field is the same as in the main content.
type ContentTranslation struct {
	// Language is a language tag such as id or pt-BR.
	Language    string `json:"language"`
	Subject     string `json:"subject,omitempty"`
	PreviewText string `json:"preview_text,omitempty"`
	// HTML and Text need an unsubscribe link; both empty is the main content.
	HTML string `json:"html,omitempty"`
	Text string `json:"text,omitempty"`
	// Design is the visual editor's design of HTML.
	Design json.RawMessage `json:"design,omitempty"`
}

// BroadcastABTestParams adds an A/B test to a broadcast. Zero fields take their default.
type BroadcastABTestParams struct {
	// From is version B's sender, on a verified domain; empty is the same as version A's.
	From string `json:"from,omitempty"`
	// Subject and PreviewText are version B's; empty is the same as version A's.
	Subject     string `json:"subject,omitempty"`
	PreviewText string `json:"preview_text,omitempty"`
	// HTML and Text are version B's content; with neither, it is the same as version A's, and with only
	// one of them, version B goes out without the other. It needs an unsubscribe link of its own.
	HTML string `json:"html,omitempty"`
	Text string `json:"text,omitempty"`
	// Design is the visual editor's design of version B's HTML.
	Design json.RawMessage `json:"design,omitempty"`
	// MoreVersions are versions C and D.
	MoreVersions []ABVersion `json:"more_versions,omitempty"`
	// SamplePercent is how much of the segment the test goes to, 10 to 100; 20 by default. 100 tests on
	// all of it, without a winner.
	SamplePercent int `json:"sample_percent,omitempty"`
	// Metric: the winner has the higher rate of it, opened (the default) or clicked.
	Metric string `json:"metric,omitempty"`
	// WaitHours is from the test to choosing the winner, 1 to 72; 4 by default.
	WaitHours int `json:"wait_hours,omitempty"`
}

// CreateBroadcastParams is the body of POST /v1/broadcasts. Content may use placeholders such as
// {{ contact.first_name | "there" }}, and must link to {{ unsubscribe_url }} to be sent.
type CreateBroadcastParams struct {
	Name        string `json:"name,omitempty"`
	From        string `json:"from,omitempty"`
	ReplyTo     string `json:"reply_to,omitempty"`
	Subject     string `json:"subject,omitempty"`
	PreviewText string `json:"preview_text,omitempty"`
	// SegmentID is required to send.
	SegmentID string `json:"segment_id,omitempty"`
	// TopicID sends only to contacts subscribed to the topic.
	TopicID string                 `json:"topic_id,omitempty"`
	HTML    string                 `json:"html,omitempty"`
	Text    string                 `json:"text,omitempty"`
	Design  json.RawMessage        `json:"design,omitempty"`
	ABTest  *BroadcastABTestParams `json:"ab_test,omitempty"`
	// Translations are the content in up to 20 other languages; not together with ABTest.
	Translations []ContentTranslation `json:"translations,omitempty"`
	// BestTime sends each contact's email at the hour they usually open email, within 24 hours of the
	// start; not together with ABTest.
	BestTime bool `json:"best_time,omitempty"`
	// Send sends the broadcast at once, or at ScheduledAt, instead of keeping a draft.
	Send        bool       `json:"send,omitempty"`
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
}

// UpdateBroadcastParams changes a draft or scheduled broadcast. Nil fields are left as they are;
// a Design of null removes it.
type UpdateBroadcastParams struct {
	Name        *string         `json:"name,omitempty"`
	From        *string         `json:"from,omitempty"`
	ReplyTo     *string         `json:"reply_to,omitempty"`
	Subject     *string         `json:"subject,omitempty"`
	PreviewText *string         `json:"preview_text,omitempty"`
	SegmentID   *string         `json:"segment_id,omitempty"`
	TopicID     *string         `json:"topic_id,omitempty"`
	HTML        *string         `json:"html,omitempty"`
	Text        *string         `json:"text,omitempty"`
	Design      json.RawMessage `json:"design,omitempty"`
	// ABTest replaces the whole A/B test.
	ABTest *BroadcastABTestParams `json:"ab_test,omitempty"`
	// RemoveABTest removes the A/B test; ABTest is then ignored.
	RemoveABTest bool `json:"-"`
	// Translations replaces all of them; an empty list removes them. Not together with ABTest.
	Translations *[]ContentTranslation `json:"translations,omitempty"`
	// BestTime sends each contact's email at the hour they usually open email. Not together with ABTest.
	BestTime *bool `json:"best_time,omitempty"`
}

// MarshalJSON sends ab_test as null for RemoveABTest.
func (p UpdateBroadcastParams) MarshalJSON() ([]byte, error) {
	type plain UpdateBroadcastParams
	if !p.RemoveABTest {
		return json.Marshal(plain(p))
	}
	p.ABTest = nil
	return json.Marshal(struct {
		plain
		ABTest *BroadcastABTestParams `json:"ab_test"`
	}{plain: plain(p)})
}

// SendBroadcastParams is the body of POST /v1/broadcasts/{id}/send.
type SendBroadcastParams struct {
	// ScheduledAt sends the broadcast at this time, up to 30 days ahead, instead of now.
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
}

// CancelBroadcastResponse is the answer to Broadcasts.Cancel.
type CancelBroadcastResponse struct {
	Broadcast Broadcast `json:"broadcast"`
	// CanceledEmails counts the emails that were still waiting to go out.
	CanceledEmails int `json:"canceled_emails"`
}

// TestBroadcastParams is the body of POST /v1/broadcasts/{id}/test.
type TestBroadcastParams struct {
	// To holds 1 to 5 addresses.
	To []string `json:"to"`
}

// TestBroadcastResponse is the answer to Broadcasts.Test and Automations.TestStep.
type TestBroadcastResponse struct {
	Sent     int      `json:"sent"`
	EmailIDs []string `json:"email_ids"`
}

// BroadcastRecipient is one email of a broadcast.
type BroadcastRecipient struct {
	EmailID string     `json:"email_id"`
	To      string     `json:"to"`
	Status  string     `json:"status"`
	SentAt  *time.Time `json:"sent_at"`
}

// ListBroadcastRecipientsParams filters GET /v1/broadcasts/{id}/recipients.
type ListBroadcastRecipientsParams struct {
	Limit  int
	Offset int
	// Status is an email status, such as bounced.
	Status string
}

// Automations

// AutomationTrigger is what starts an automation's runs: Type event with EventName, segment
// with SegmentID, or property with Property.
type AutomationTrigger struct {
	Type      string `json:"type"`
	EventName string `json:"event_name,omitempty"`
	SegmentID string `json:"segment_id,omitempty"`
	Property  string `json:"property,omitempty"`
}

// AutomationStep is one step of an automation: Type send_email, delay, condition,
// wait_for_event, add_to_segment, contact_update, topic_update, skip_repeats or contact_delete,
// with its Config as JSON, such as {"duration": "3 days"} for a delay and {} for contact_delete.
// WaitForEventStepConfig, AddToSegmentStepConfig, ContactUpdateStepConfig, TopicUpdateStepConfig
// and SkipRepeatsStepConfig marshal into the others.
type AutomationStep struct {
	Key    string          `json:"key"`
	Type   string          `json:"type"`
	Config json.RawMessage `json:"config"`
	// Branches, on a condition only, sends the run on in one of two lists of steps instead of
	// ending it when the condition is not met. Such a condition is the last step of its list.
	Branches *AutomationStepBranches `json:"branches,omitempty"`
}

// AutomationStepBranches are a condition's two branches, nested at most 5 deep. The run ends at
// the end of the branch it took; an empty one ends it at once.
type AutomationStepBranches struct {
	ConditionMet    []AutomationStep `json:"condition_met"`
	ConditionNotMet []AutomationStep `json:"condition_not_met"`
}

// AddToSegmentStepConfig is the Config of an add_to_segment step: the contact joins the segment,
// and nothing happens when it is in it already.
type AddToSegmentStepConfig struct {
	SegmentID string `json:"segment_id"`
}

// ContactUpdateStepConfig is the Config of a contact_update step: the fields that are set change
// the contact as Contacts.Update does, at least one to activate. Each property must be defined,
// with a value of its type, or be an AutomationVariable. To set FirstName, LastName, Language
// or Unsubscribed from a variable, marshal a map instead, such as
// map[string]any{"first_name": AutomationVariable{Var: "event.first_name"}}.
type ContactUpdateStepConfig struct {
	FirstName    *string `json:"first_name,omitempty"`
	LastName     *string `json:"last_name,omitempty"`
	Language     *string `json:"language,omitempty"`
	Unsubscribed *bool   `json:"unsubscribed,omitempty"`
	// Properties are merged into the contact's; a nil value removes one.
	Properties map[string]any `json:"properties,omitempty"`
}

// AutomationVariable is a value read when the step runs: Var event.<field> from the triggering
// event, or contact.<field> from the contact. One without a value leaves the field as it is.
type AutomationVariable struct {
	Var string `json:"var"`
}

// WaitForEventStepConfig is the Config of a wait_for_event step: the run waits until the contact
// receives the custom event, or until Timeout, and goes on with the next step either way. The
// event's payload is kept on the run in WaitEvents, which later conditions read as
// wait_events.<event_name>[.<field>].
type WaitForEventStepConfig struct {
	EventName string `json:"event_name"`
	// Timeout is a duration as a delay takes, such as "3 days"; at most and by default "30 days".
	Timeout string `json:"timeout,omitempty"`
	// FilterRule is a condition the event must match: its event.<field> fields read the event
	// that arrives, contact.<field> the contact, and a {"var": "event.<field>"} value the event
	// that started the run.
	FilterRule json.RawMessage `json:"filter_rule,omitempty"`
}

// TopicUpdateStepConfig is the Config of a topic_update step: the contact opts in to or out of the
// topic.
type TopicUpdateStepConfig struct {
	TopicID string `json:"topic_id"`
	// Subscription is opt_in or opt_out.
	Subscription string `json:"subscription"`
}

// SkipRepeatsStepConfig is the Config of a skip_repeats step: the run ends (skipped, with
// StatusReason skip_repeats) when the contact already went through the step.
type SkipRepeatsStepConfig struct {
	// Skip is for (with Duration) or always (the last 180 days, runs it skipped included).
	Skip string `json:"skip"`
	// Duration, with for, is from 1 hour to 90 days, such as "7 days".
	Duration string `json:"duration,omitempty"`
}

// AutomationExitEvent ends the contact's runs early, as exited, when the contact receives the event:
// once an order is paid, no more cart reminders.
type AutomationExitEvent struct {
	EventName string `json:"event_name"`
	// FilterRule is a condition the event must match, read as WaitForEventStepConfig's.
	FilterRule json.RawMessage `json:"filter_rule,omitempty"`
}

// AutomationGoal is the event that counts a run as having reached the automation's goal, without
// ending it.
type AutomationGoal struct {
	EventName string `json:"event_name"`
	// FilterRule is a condition the event must match, read as WaitForEventStepConfig's.
	FilterRule json.RawMessage `json:"filter_rule,omitempty"`
}

// Automation sends marketing email when its trigger fires for a contact.
type Automation struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Status is draft, active or paused.
	Status  string            `json:"status"`
	Trigger AutomationTrigger `json:"trigger"`
	// Steps have an empty Config in Automations.List.
	Steps []AutomationStep `json:"steps"`
	// ExitEvents are the events that end a contact's run early.
	ExitEvents []AutomationExitEvent `json:"exit_events"`
	// ExitCondition ends a contact's run early, before its next step, once the contact matches it;
	// null without one.
	ExitCondition json.RawMessage `json:"exit_condition"`
	// Goal counts the runs whose contact receives its event; nil without one.
	Goal        *AutomationGoal `json:"goal"`
	ActivatedAt *time.Time      `json:"activated_at"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	// Stats is set by Automations.Get.
	Stats *AutomationStats `json:"stats,omitempty"`
	// ABTests are the results of each A/B test in the steps, since its versions last changed; set by
	// Automations.Get.
	ABTests []AutomationABTest `json:"ab_tests,omitempty"`
}

// AutomationABTest is how the versions of a send_email step do.
type AutomationABTest struct {
	// Key is the step's.
	Key    string               `json:"key"`
	Metric string               `json:"metric"`
	Stats  BroadcastABTestStats `json:"stats"`
	Result ABTestResult         `json:"result"`
}

// AutomationStats counts an automation's runs by status, and the emails it sent.
type AutomationStats struct {
	Runs          int `json:"runs"`
	Running       int `json:"running"`
	Completed     int `json:"completed"`
	Failed        int `json:"failed"`
	Canceled      int `json:"canceled"`
	Skipped       int `json:"skipped"`
	QuotaExceeded int `json:"quota_exceeded"`
	Exited        int `json:"exited"`
	Emails        int `json:"emails"`
	// GoalReached is how many runs' contacts received the goal's event while the run was in progress, or
	// within 30 days of its start.
	GoalReached int `json:"goal_reached"`
}

// CreateAutomationParams is the body of POST /v1/automations.
type CreateAutomationParams struct {
	Name    string             `json:"name,omitempty"`
	Trigger *AutomationTrigger `json:"trigger,omitempty"`
	Steps   []AutomationStep   `json:"steps,omitempty"`
	// ExitEvents, at most 5, end a contact's run early.
	ExitEvents []AutomationExitEvent `json:"exit_events,omitempty"`
	// ExitCondition is a condition checked before each step: once the contact matches, its run ends as
	// exited. Fields start with contact., segment., topic. or event.
	ExitCondition json.RawMessage `json:"exit_condition,omitempty"`
	Goal          *AutomationGoal `json:"goal,omitempty"`
	// Status active activates the automation at once; empty keeps a draft.
	Status string `json:"status,omitempty"`
}

// UpdateAutomationParams changes an automation. Nil and empty fields are left as they are.
type UpdateAutomationParams struct {
	Name    *string            `json:"name,omitempty"`
	Trigger *AutomationTrigger `json:"trigger,omitempty"`
	Steps   []AutomationStep   `json:"steps,omitempty"`
	// ExitEvents replace the automation's; a pointer to an empty list removes them.
	ExitEvents *[]AutomationExitEvent `json:"exit_events,omitempty"`
	// ExitCondition replaces the automation's; json.RawMessage("null") removes it.
	ExitCondition json.RawMessage `json:"exit_condition,omitempty"`
	// Goal replaces the automation's, as the JSON of an AutomationGoal; json.RawMessage("null") removes it.
	Goal json.RawMessage `json:"goal,omitempty"`
}

// ListAutomationsParams filters GET /v1/automations.
type ListAutomationsParams struct {
	Limit  int
	Offset int
	// Status is draft, active or paused.
	Status string
}

// AutomationRun is one contact going through an automation's steps.
type AutomationRun struct {
	ID           string `json:"id"`
	AutomationID string `json:"automation_id"`
	ContactID    string `json:"contact_id"`
	Email        string `json:"email"`
	// Status is running, completed, skipped, canceled, quota_exceeded, failed or exited.
	Status string `json:"status"`
	// StatusReason is such as contact_deleted, skip_repeats, exit_event, exit_condition, marketing_limit_reached,
	// card_required or internal_error.
	StatusReason string `json:"status_reason,omitempty"`
	// ExitEvent is the exit event that ended an exited run; empty when the exit condition did.
	ExitEvent string `json:"exit_event,omitempty"`
	// CurrentStep is the key of the step the run is at.
	CurrentStep string `json:"current_step"`
	// Payload is the triggering event's payload.
	Payload map[string]any      `json:"payload"`
	Steps   []AutomationRunStep `json:"steps"`
	// WaitEvents are the payloads of the events its wait_for_event steps received, by event name.
	WaitEvents map[string]map[string]any `json:"wait_events"`
	// GoalAt is when the contact received the automation's goal event; nil when it did not.
	GoalAt      *time.Time `json:"goal_at"`
	NextRunAt   *time.Time `json:"next_run_at"`
	StartedAt   time.Time  `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	// RetryOf is the failed run this run retries; RetriedRunID the run that retries this one.
	RetryOf      string `json:"retry_of,omitempty"`
	RetriedRunID string `json:"retried_run_id,omitempty"`
}

// AutomationRunStep is one step a run went through.
type AutomationRunStep struct {
	Key  string `json:"key"`
	Type string `json:"type"`
	// Status is completed, skipped, waiting or failed.
	Status string `json:"status"`
	// Reason is such as contact_deleted, already_in_segment, no_change, segment_not_found,
	// topic_not_found, property_not_found, property_type_mismatch, skip_repeats, or received or
	// timed_out for a wait_for_event step.
	Reason string `json:"reason,omitempty"`
	// Branch is the branch a condition with branches took: condition_met or condition_not_met.
	Branch string `json:"branch,omitempty"`
	// EmailID is the email a send_email step sent.
	EmailID string `json:"email_id,omitempty"`
	// SegmentID is the segment an add_to_segment step added the contact to.
	SegmentID string `json:"segment_id,omitempty"`
	// Changes is what a contact_update step changed.
	Changes *ContactChanges `json:"changes,omitempty"`
	// TopicID and Subscription are the topic a topic_update step changed and what it set.
	TopicID      string `json:"topic_id,omitempty"`
	Subscription string `json:"subscription,omitempty"`
	// EventName is the event a wait_for_event step waits for, and Until when it stops waiting.
	EventName   string     `json:"event_name,omitempty"`
	Until       *time.Time `json:"until,omitempty"`
	StartedAt   time.Time  `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
}

// ContactChanges is what a contact_update step changed: the new values of the fields that did.
type ContactChanges struct {
	FirstName    *string `json:"first_name,omitempty"`
	LastName     *string `json:"last_name,omitempty"`
	Language     *string `json:"language,omitempty"`
	Unsubscribed *bool   `json:"unsubscribed,omitempty"`
	// Properties holds the properties that changed; a removed one is nil.
	Properties map[string]any `json:"properties,omitempty"`
}

// TestAutomationStepParams is the body of POST /v1/automations/{id}/steps/{step_key}/test.
type TestAutomationStepParams struct {
	// To holds 1 to 5 addresses.
	To []string `json:"to"`
	// Payload is a sample event for the {{ event.<field> }} placeholders.
	Payload map[string]any `json:"payload,omitempty"`
}

// ListAutomationRunsParams filters GET /v1/automations/{id}/runs.
type ListAutomationRunsParams struct {
	Limit  int
	Offset int
	// Status keeps runs with any of these statuses, such as running and failed.
	Status []string
}

// CustomEvent is an event automations can start on, such as user.created.
type CustomEvent struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Schema maps payload fields to string, number, boolean or date; nil for none.
	Schema         map[string]string `json:"schema"`
	Received30d    int               `json:"received_30d"`
	LastReceivedAt *time.Time        `json:"last_received_at"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

// CreateEventParams is the body of POST /v1/events.
type CreateEventParams struct {
	// Name is up to 100 letters, digits, ., :, - or _.
	Name   string            `json:"name"`
	Schema map[string]string `json:"schema,omitempty"`
}

// UpdateEventParams is the body of PATCH /v1/events/{id}. A nil Schema removes it.
type UpdateEventParams struct {
	Schema map[string]string `json:"schema"`
}

// SendEventParams is the body of POST /v1/events/send. Name the contact with Email or
// ContactID, not both.
type SendEventParams struct {
	Event     string         `json:"event"`
	Email     string         `json:"email,omitempty"`
	ContactID string         `json:"contact_id,omitempty"`
	Payload   map[string]any `json:"payload,omitempty"`

	// IdempotencyKey is sent as the Idempotency-Key header: for 24 hours, the same key for the same
	// event and contact starts nothing more.
	IdempotencyKey string `json:"-"`
}

// SendEventResponse is the answer to Events.Send.
type SendEventResponse struct {
	Object      string `json:"object"`
	Event       string `json:"event"`
	RunsStarted int    `json:"runs_started"`
}

// Analytics

// AnalyticsParams filters GET /v1/analytics. Days (default 30, at most 366) or From and To
// choose the range.
type AnalyticsParams struct {
	Days int
	// From and To are dates, YYYY-MM-DD.
	From string
	To   string
	// TZ is an IANA time zone, such as Asia/Jakarta; UTC when empty.
	TZ     string
	Status string
	// Source is api or smtp.
	Source string
	Stream string
	// Domain is the sender's domain, such as acme.com.
	Domain string
	// Tag is name:value, such as category:receipt, or a tag's name for all its values.
	Tag string
	// TemplateID keeps the emails sent with one template.
	TemplateID string
}

// AnalyticsCounts counts emails: Sent by the day they were created, the others by the day it
// happened, once per email.
type AnalyticsCounts struct {
	Sent      int `json:"sent"`
	Delivered int `json:"delivered"`
	Opened    int `json:"opened"`
	// MachineOpened is how many of Opened were only loaded by the email app itself.
	MachineOpened int `json:"machine_opened"`
	Clicked       int `json:"clicked"`
	Bounced       int `json:"bounced"`
	Complained    int `json:"complained"`
}

// AnalyticsDay is one day's counts.
type AnalyticsDay struct {
	// Date is YYYY-MM-DD.
	Date string `json:"date"`
	AnalyticsCounts
}

// AnalyticsRates are percentages: of emails sent, and opens and clicks of emails delivered.
type AnalyticsRates struct {
	DeliveryRate  float64 `json:"delivery_rate"`
	OpenRate      float64 `json:"open_rate"`
	ClickRate     float64 `json:"click_rate"`
	BounceRate    float64 `json:"bounce_rate"`
	ComplaintRate float64 `json:"complaint_rate"`
}

// DomainAnalytics is one sender domain's emails created in the range.
type DomainAnalytics struct {
	Domain     string `json:"domain"`
	Emails     int    `json:"emails"`
	Delivered  int    `json:"delivered"`
	Bounced    int    `json:"bounced"`
	Opened     int    `json:"opened"`
	Complained int    `json:"complained"`
	// Rates are in percent of Emails.
	Rates DomainRates `json:"rates"`
}

// ProviderAnalytics is the recipients (Cc and Bcc included) at one mailbox provider of the emails
// created in the range. Emails that were not sent do not count.
type ProviderAnalytics struct {
	// Provider is gmail (Google Workspace included), outlook (Microsoft 365 included), yahoo,
	// icloud or other.
	Provider   string `json:"provider"`
	Recipients int    `json:"recipients"`
	Delivered  int    `json:"delivered"`
	Bounced    int    `json:"bounced"`
	Opened     int    `json:"opened"`
	Complained int    `json:"complained"`
	// Rates are in percent of Recipients.
	Rates DomainRates `json:"rates"`
}

// TagAnalytics is the emails created in the range with one tag. An email counts under each of its
// tags; the tags Postilon gives broadcasts and automations are left out.
type TagAnalytics struct {
	Name       string `json:"name"`
	Value      string `json:"value"`
	Emails     int    `json:"emails"`
	Delivered  int    `json:"delivered"`
	Bounced    int    `json:"bounced"`
	Opened     int    `json:"opened"`
	Clicked    int    `json:"clicked"`
	Complained int    `json:"complained"`
	// Rates are in percent of Emails.
	Rates TagRates `json:"rates"`
}

// TemplateAnalytics is the emails created in the range that were sent with one template.
type TemplateAnalytics struct {
	TemplateID string `json:"template_id"`
	// Name is empty when the template was deleted.
	Name       string `json:"name"`
	Emails     int    `json:"emails"`
	Delivered  int    `json:"delivered"`
	Bounced    int    `json:"bounced"`
	Opened     int    `json:"opened"`
	Clicked    int    `json:"clicked"`
	Complained int    `json:"complained"`
	// Rates are in percent of Emails.
	Rates TagRates `json:"rates"`
}

// TagRates are the outcomes of a tag's or template's emails in percent.
type TagRates struct {
	Delivered  float64 `json:"delivered"`
	Bounced    float64 `json:"bounced"`
	Opened     float64 `json:"opened"`
	Clicked    float64 `json:"clicked"`
	Complained float64 `json:"complained"`
}

// LinkAnalytics is the clicks on one link in the range. A link is counted without its query and
// fragment; links to unsubscribe are left out.
type LinkAnalytics struct {
	URL    string `json:"url"`
	Clicks int    `json:"clicks"`
	// Emails is how many emails it was clicked in.
	Emails int `json:"emails"`
}

// DomainRates are the outcomes of a sender domain in percent of its emails, or of a mailbox
// provider in percent of its recipients.
type DomainRates struct {
	Delivered  float64 `json:"delivered"`
	Bounced    float64 `json:"bounced"`
	Opened     float64 `json:"opened"`
	Complained float64 `json:"complained"`
}

// BounceCounts counts the emails that bounced in the range by Amazon SES's bounce type, and
// those not sent because a recipient was suppressed.
type BounceCounts struct {
	Permanent    int `json:"permanent"`
	Transient    int `json:"transient"`
	Undetermined int `json:"undetermined"`
	Suppressed   int `json:"suppressed"`
}

// AnalyticsReport is the answer to Analytics.Get.
type AnalyticsReport struct {
	From      string              `json:"from"`
	To        string              `json:"to"`
	TZ        string              `json:"tz"`
	Series    []AnalyticsDay      `json:"series"`
	Totals    AnalyticsCounts     `json:"totals"`
	Rates     AnalyticsRates      `json:"rates"`
	Domains   []DomainAnalytics   `json:"domains"`
	Providers []ProviderAnalytics `json:"providers"`
	Tags      []TagAnalytics      `json:"tags"`
	Templates []TemplateAnalytics `json:"templates"`
	Links     []LinkAnalytics     `json:"links"`
	Bounces   BounceCounts        `json:"bounces"`
}

// Workspace

// WorkspaceUsage is the answer to Workspaces.Usage.
type WorkspaceUsage struct {
	Domains int `json:"domains"`
	// DomainsLimit is how many domains the plan allows, -1 for no limit.
	DomainsLimit int `json:"domains_limit"`
	// APIRateLimit is the requests per second the workspace may make.
	APIRateLimit int `json:"api_rate_limit"`
	Members      int `json:"members"`
	// Invited counts pending invitations.
	Invited int `json:"invited"`
}

// AuditLogParams filters Workspaces.ListAuditLog.
type AuditLogParams struct {
	Limit  int
	Offset int
	// Type is the part of the action before the dot, such as account, api_key or domain.
	Type string
	// Actor is a person's user ID, or api for API keys and connected apps.
	Actor string
	// Days keeps the last 1, 7, 30, 90 or 365 days; From and To win over it.
	Days int
	// From keeps entries made on this day (YYYY-MM-DD) or later, To on this day or earlier.
	From, To string
	// TZ is an IANA time zone for From and To, UTC when empty.
	TZ string
}

// AuditLogEntry is one change in the workspace, or one sign-in of a member.
type AuditLogEntry struct {
	ID string `json:"id"`
	// ActorType is user, api_key, app, editor or system. For editor, someone in the embedded template
	// editor, ActorName is the session's customer.
	ActorType string `json:"actor_type"`
	ActorID   string `json:"actor_id"`
	// ActorName is empty for a person who deleted their account.
	ActorName string `json:"actor_name"`
	// ActorEmail is for people only.
	ActorEmail string `json:"actor_email"`
	// Action is such as api_key.created, domain.deleted or account.signed_in; new ones may be added.
	Action     string `json:"action"`
	TargetID   string `json:"target_id"`
	TargetName string `json:"target_name"`
	// Detail is what changed, by the action.
	Detail    map[string]any `json:"detail"`
	CreatedAt time.Time      `json:"created_at"`
}

// API keys

// APIKey is an API key, without its secret.
type APIKey struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	Name        string `json:"name"`
	// KeyPrefix is the key's first characters, to tell it apart.
	KeyPrefix string `json:"key_prefix"`
	// Scope is full_access, sending_access or custom.
	Scope string `json:"scope"`
	// Permissions are what a key with the scope custom may do, as in CreateAPIKeyParams.
	Permissions map[string]string `json:"permissions,omitempty"`
	// Environment is live or test.
	Environment string `json:"environment"`
	// IPAllowlist, when set, are the only IPv4 ranges the key works from, in CIDR notation.
	IPAllowlist []string `json:"ip_allowlist,omitempty"`
	// DomainID, when set, is the only domain the key sends from.
	DomainID string `json:"domain_id,omitempty"`
	// Stream, when set, is the only stream the key sends in.
	Stream     string     `json:"stream,omitempty"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	// PausedAt is set while the key is refused until it is resumed.
	PausedAt  *time.Time `json:"paused_at,omitempty"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
	// Status is active, paused, revoked or expired.
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateAPIKeyParams is the body of POST /v1/api-keys. Name is required.
type CreateAPIKeyParams struct {
	Name string `json:"name"`
	// Scope is full_access (the default), sending_access, which can only call /v1/emails, or custom,
	// which can only do what Permissions allow.
	Scope string `json:"scope,omitempty"`
	// Permissions, for the scope custom, give "read" or "write" (which includes read) for emails,
	// templates, domains, audience, broadcasts, automations, inboxes, webhooks, suppressions, streams,
	// analytics and logs. A part that is left out is closed to the key. The audit_log can only be read,
	// and only an Owner or Admin gives it, in the dashboard.
	Permissions map[string]string `json:"permissions,omitempty"`
	// Environment is live (the default) or test.
	Environment string `json:"environment,omitempty"`
	// ExpiresInDays is the days until the key expires, at most 3650; 0 never.
	ExpiresInDays int `json:"expires_in_days,omitempty"`
	// DomainID limits the key to sending from this domain.
	DomainID string `json:"domain_id,omitempty"`
	// Stream limits the key to sending in this stream.
	Stream string `json:"stream,omitempty"`
	// IPAllowlist limits the key to these IPv4 addresses or CIDR ranges, at most 50.
	IPAllowlist []string `json:"ip_allowlist,omitempty"`
}

// CreateAPIKeyResponse is the answer to APIKeys.Create.
type CreateAPIKeyResponse struct {
	APIKey APIKey `json:"api_key"`
	// Token is the key itself (ps_live_… or ps_test_…), returned only this once.
	Token string `json:"token"`
}

// Credits

// CreditsParams changes GET /v1/credits.
type CreditsParams struct {
	// TZ is an IANA time zone for the months of MonthlyUsage, such as Asia/Jakarta; UTC when empty.
	TZ string
}

// Plan is the workspace's monthly plan. Its emails are used before credits.
type Plan struct {
	// ID is free, or a paid plan such as pro_30k.
	ID string `json:"id"`
	// Next is a smaller plan that starts at ResetsAt, or "".
	Next string `json:"next"`
	// EndsAt is when a canceled plan ends, or nil.
	EndsAt *time.Time `json:"ends_at"`
	// Emails are the plan's emails this month: one per recipient, and one more for each MB of
	// attachments above the first.
	Emails int `json:"emails"`
	Used   int `json:"used"`
	// ResetsAt is when the next month starts, nil without emails. Unused emails do not carry over.
	ResetsAt *time.Time `json:"resets_at"`
	// UnpaidSince is since when the renewal could not be charged, or nil. The emails stop 3 days later.
	UnpaidSince *time.Time `json:"unpaid_since"`
}

// CreditsSummary is the workspace's plan and credit balance, the answer to Credits.Get.
type CreditsSummary struct {
	Plan Plan `json:"plan"`
	// CreditBalance is the credits for emails beyond the plan's.
	CreditBalance int `json:"credit_balance"`
	// NextExpiry is the next unused credits to expire (credits last 90 days), or nil.
	NextExpiry *CreditExpiry `json:"next_expiry"`
	// LiveSent24h counts the live recipients sent in the last 24 hours.
	LiveSent24h int `json:"live_sent_24h"`
	// MonthlyUsage is the emails used per month, the plan's and credits, the last 12 months with any use, newest first.
	MonthlyUsage []MonthUsage `json:"monthly_usage"`
}

// CreditExpiry is when credits expire, and how many.
type CreditExpiry struct {
	At      time.Time `json:"at"`
	Credits int       `json:"credits"`
}

// MonthUsage is the credits used in one month.
type MonthUsage struct {
	// Month is YYYY-MM.
	Month   string `json:"month"`
	Credits int    `json:"credits"`
}

// CreditLedgerEntry is one change of the credit balance.
type CreditLedgerEntry struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	// Amount is positive when credits were added, negative when they were used.
	Amount       int `json:"amount"`
	BalanceAfter int `json:"balance_after"`
	// TransactionType is signup_bonus, topup, auto_recharge, usage, refund or another type.
	TransactionType string `json:"transaction_type"`
	Description     string `json:"description"`
	// ExpiresAt is when the credits this entry added expire.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}
