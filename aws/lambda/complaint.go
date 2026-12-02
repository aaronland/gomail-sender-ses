package lambda

import (
	"time"
)

type SESComplaint struct {
	ComplainedRecipients  []ComplainedRecipient `json:"complainedRecipients"`
	Timestamp             time.Time             `json:"timestamp"`
	FeedbackID            string                `json:"feedbackId"`
	ComplaintSubType      string                `json:"complaintSubType,omitempty"`      // e.g., "OnAccountSuppressionList"
	UserAgent             string                `json:"userAgent,omitempty"`             // Email client/ISP that reported spam
	ComplaintFeedbackType string                `json:"complaintFeedbackType,omitempty"` // e.g., "abuse", "fraud", "not-spam"
	ArrivalDate           *time.Time            `json:"arrivalDate,omitempty"`
}

type ComplainedRecipient struct {
	EmailAddress string `json:"emailAddress"`
}
