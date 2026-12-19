package iletops

import "time"

// Tag, e-postayı sınıflandırmak için ad-değer çifti.
type Tag struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// TemplateRef, yayımlanmış bir şablonla gönderim. ID şablon kimliği ya da alias olabilir.
type TemplateRef struct {
	ID        string         `json:"id"`
	Variables map[string]any `json:"variables,omitempty"`
}

// Attachment, e-postaya eklenecek dosya. Content ham içeriktir; JSON'a base64 olarak yazılır.
type Attachment struct {
	Filename    string `json:"filename"`
	Content     []byte `json:"content"`
	ContentType string `json:"content_type,omitempty"`
	// ContentID doluysa ek satır içidir; HTML'de cid:<ContentID> ile çağrılır.
	ContentID string `json:"content_id,omitempty"`
}

// SendEmailRequest, POST /emails gövdesi. From "Ad <adres@alan.com>" biçiminde olabilir; alan adı doğrulanmış olmalıdır.
type SendEmailRequest struct {
	From        string            `json:"from,omitempty"`
	To          []string          `json:"to"`
	Cc          []string          `json:"cc,omitempty"`
	Bcc         []string          `json:"bcc,omitempty"`
	ReplyTo     []string          `json:"reply_to,omitempty"`
	Subject     string            `json:"subject,omitempty"`
	HTML        string            `json:"html,omitempty"`
	Text        string            `json:"text,omitempty"`
	Template    *TemplateRef      `json:"template,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
	Tags        []Tag             `json:"tags,omitempty"`
	ScheduledAt *time.Time        `json:"scheduled_at,omitempty"`
	Attachments []Attachment      `json:"attachments,omitempty"`
}

// SendEmailResponse, kabul edilen e-postanın kimliği.
type SendEmailResponse struct {
	ID string `json:"id"`
}

type EmailEvent struct {
	Type       string         `json:"type"`
	Recipient  *string        `json:"recipient"`
	Detail     map[string]any `json:"detail"`
	OccurredAt time.Time      `json:"occurred_at"`
}

type Email struct {
	ID          string       `json:"id"`
	From        string       `json:"from"`
	To          []string     `json:"to"`
	Cc          []string     `json:"cc"`
	Bcc         []string     `json:"bcc"`
	ReplyTo     []string     `json:"reply_to"`
	Subject     string       `json:"subject"`
	Status      string       `json:"status"`
	Tags        []Tag        `json:"tags"`
	ScheduledAt *time.Time   `json:"scheduled_at"`
	CreatedAt   time.Time    `json:"created_at"`
	HTML        *string      `json:"html,omitempty"`
	Text        *string      `json:"text,omitempty"`
	Events      []EmailEvent `json:"events,omitempty"`
}

type EmailList struct {
	Data    []Email `json:"data"`
	HasMore bool    `json:"has_more"`
}

type ListEmailsParams struct {
	// 1-100, varsayılan 20.
	Limit int
	// Bu kimlikten sonraki (daha eski) kayıtlar.
	After    string
	Status   string
	DomainID string
	// Konu, gönderen ya da alıcıda aranır.
	Query string
}

type DNSRecord struct {
	Purpose  string   `json:"purpose"`
	Type     string   `json:"type"`
	Name     string   `json:"name"`
	Value    string   `json:"value"`
	Priority *int     `json:"priority,omitempty"`
	Required bool     `json:"required"`
	Status   string   `json:"status"`
	Found    []string `json:"found"`
}

// Region gönderim bölgesidir.
type Region string

const (
	RegionTurkey       Region = "tr"
	RegionFrankfurt    Region = "eu"
	RegionWashingtonDC Region = "us"
)

type Domain struct {
	ID            string      `json:"id"`
	Name          string      `json:"name"`
	Status        string      `json:"status"`
	Region        Region      `json:"region"`
	Records       []DNSRecord `json:"records"`
	LastCheckedAt *time.Time  `json:"last_checked_at"`
	VerifiedAt    *time.Time  `json:"verified_at"`
	OpenTracking  bool        `json:"open_tracking"`
	ClickTracking bool        `json:"click_tracking"`
	CreatedAt     time.Time   `json:"created_at"`
}

type UpdateDomainRequest struct {
	OpenTracking  *bool `json:"open_tracking,omitempty"`
	ClickTracking *bool `json:"click_tracking,omitempty"`
}

type TemplateVariable struct {
	Key      string  `json:"key"`
	Fallback *string `json:"fallback"`
}

type Template struct {
	ID                    string             `json:"id"`
	Name                  string             `json:"name"`
	Alias                 *string            `json:"alias"`
	Subject               string             `json:"subject"`
	HTML                  *string            `json:"html"`
	Text                  *string            `json:"text"`
	From                  *string            `json:"from"`
	ReplyTo               *string            `json:"reply_to"`
	Variables             []TemplateVariable `json:"variables"`
	PublishedVersion      *int               `json:"published_version"`
	HasUnpublishedChanges bool               `json:"has_unpublished_changes"`
	CreatedAt             time.Time          `json:"created_at"`
	UpdatedAt             time.Time          `json:"updated_at"`
}

type TemplateRequest struct {
	Name      string             `json:"name,omitempty"`
	Alias     *string            `json:"alias,omitempty"`
	Subject   string             `json:"subject,omitempty"`
	HTML      *string            `json:"html,omitempty"`
	Text      *string            `json:"text,omitempty"`
	From      *string            `json:"from,omitempty"`
	ReplyTo   *string            `json:"reply_to,omitempty"`
	Variables []TemplateVariable `json:"variables,omitempty"`
}

type RenderedTemplate struct {
	Subject string  `json:"subject"`
	HTML    *string `json:"html"`
	Text    *string `json:"text"`
	Version *int    `json:"version"`
}

type Suppression struct {
	ID            string    `json:"id"`
	Email         string    `json:"email"`
	Reason        string    `json:"reason"`
	SourceEmailID *string   `json:"source_email_id"`
	CreatedAt     time.Time `json:"created_at"`
}

type Webhook struct {
	ID        string    `json:"id"`
	URL       string    `json:"url"`
	Events    []string  `json:"events"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	// Secret yalnızca oluşturma yanıtında doludur; saklayın.
	Secret string `json:"secret,omitempty"`
}

type UpdateWebhookRequest struct {
	URL     *string  `json:"url,omitempty"`
	Events  []string `json:"events,omitempty"`
	Enabled *bool    `json:"enabled,omitempty"`
}

type Deleted struct {
	ID      string `json:"id"`
	Deleted bool   `json:"deleted"`
}

type DeliverabilityFinding struct {
	Code     string   `json:"code"`
	Severity string   `json:"severity"`
	Message  string   `json:"message"`
	Detail   string   `json:"detail,omitempty"`
	Clients  []string `json:"clients,omitempty"`
}

// DeliverabilityCheckRequest: içerik (Subject/HTML/Text), EmailID ya da TemplateID alanlarından yalnızca biri.
type DeliverabilityCheckRequest struct {
	Subject    string `json:"subject,omitempty"`
	HTML       string `json:"html,omitempty"`
	Text       string `json:"text,omitempty"`
	Kind       string `json:"kind,omitempty"`
	EmailID    string `json:"email_id,omitempty"`
	TemplateID string `json:"template_id,omitempty"`
}

type DeliverabilityCheck struct {
	Score         int                     `json:"score"`
	Findings      []DeliverabilityFinding `json:"findings"`
	Compatibility []DeliverabilityFinding `json:"compatibility"`
}

type DMARCPolicy struct {
	Policy          string   `json:"policy"`
	Pct             int      `json:"pct"`
	Rua             []string `json:"rua"`
	SubdomainPolicy *string  `json:"subdomain_policy"`
}

type DomainHealth struct {
	Domain        string                  `json:"domain"`
	Score         int                     `json:"score"`
	DMARC         *DMARCPolicy            `json:"dmarc"`
	WindowDays    int                     `json:"window_days"`
	Sent          int                     `json:"sent"`
	BounceRate    *float64                `json:"bounce_rate"`
	ComplaintRate *float64                `json:"complaint_rate"`
	Findings      []DeliverabilityFinding `json:"findings"`
	CheckedAt     time.Time               `json:"checked_at"`
}

// WebhookEvent, webhook ile gelen olay. Data alanları olay türüne göre değişir.
type WebhookEvent struct {
	Type      string         `json:"type"`
	CreatedAt time.Time      `json:"created_at"`
	Data      map[string]any `json:"data"`
}

// String, isteğe bağlı metin alanları için yardımcı: iletops.String("değer").
func String(v string) *string { return &v }

// Bool, isteğe bağlı mantıksal alanlar için yardımcı.
func Bool(v bool) *bool { return &v }
