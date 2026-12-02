package lambda

import (
	"time"
)

type SESMail struct {
	Timestamp        time.Time           `json:"timestamp"`
	MessageID        string              `json:"messageId"`
	Source           string              `json:"source"`
	SourceArn        string              `json:"sourceArn,omitempty"`
	SourceIP         string              `json:"sourceIp,omitempty"`
	SendingAccountID string              `json:"sendingAccountId,omitempty"`
	CallerIdentity   string              `json:"callerIdentity,omitempty"`
	Destination      []string            `json:"destination"`
	HeadersTruncated bool                `json:"headersTruncated,omitempty"`
	Headers          []SESMailHeader     `json:"headers,omitempty"`
	CommonHeaders    *SESCommonHeaders   `json:"commonHeaders,omitempty"`
	Tags             map[string][]string `json:"tags,omitempty"` // Present when using SES Configuration Sets
}

type SESMailHeader struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type SESCommonHeaders struct {
	From       []string `json:"from,omitempty"`
	To         []string `json:"to,omitempty"`
	Cc         []string `json:"cc,omitempty"`
	Bcc        []string `json:"bcc,omitempty"`
	ReplyTo    []string `json:"replyTo,omitempty"`
	ReturnPath string   `json:"returnPath,omitempty"`
	Date       string   `json:"date,omitempty"`
	Subject    string   `json:"subject,omitempty"`
	MessageID  string   `json:"messageId,omitempty"`
}
