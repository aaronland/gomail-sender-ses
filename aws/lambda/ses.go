package lambda

type SESEvent struct {
	EventType        string        `json:"eventType"`        // "Bounce" or "Complaint"
	NotificationType string        `json:"notificationType"` // Legacy fallback
	Bounce           *SESBounce    `json:"bounce,omitempty"`
	Complaint        *SESComplaint `json:"complaint,omitempty"`
	Mail             SESMail       `json:"mail"`
}
