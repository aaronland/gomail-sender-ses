package lambda

import (
	"time"
)

type SESBounce struct {
	BounceType        string             `json:"bounceType"`    // e.g., "Undetermined", "Permanent", "Transient"
	BounceSubType     string             `json:"bounceSubType"` // e.g., "General", "NoEmail", "Suppressed", "MailboxFull"
	BouncedRecipients []BouncedRecipient `json:"bouncedRecipients"`
	Timestamp         time.Time          `json:"timestamp"`
	FeedbackID        string             `json:"feedbackId"`
	RemoteMtaIP       string             `json:"remoteMtaIp,omitempty"`  // IP address of the MTA that reported the bounce
	ReportingMTA      string             `json:"reportingMTA,omitempty"` // Value of the Reporting-MTA field from the DSN
}

type BouncedRecipient struct {
	EmailAddress   string `json:"emailAddress"`
	Action         string `json:"action,omitempty"`         // e.g., "failed"
	Status         string `json:"status,omitempty"`         // e.g., "5.1.1" (SMTP status code)
	DiagnosticCode string `json:"diagnosticCode,omitempty"` // Detailed error message from the receiving mail server
}
