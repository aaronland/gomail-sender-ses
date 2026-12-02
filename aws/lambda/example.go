package lambda

import (
	"context"
	"log/slog"
)

func HandleComplaintExample(ctx context.Context, complaint *SESComplaint) error {

	for _, recipient := range complaint.ComplainedRecipients {

		logger := slog.Default()
		logger = logger.With("email", recipient.EmailAddress)
		logger = logger.With("type", complaint.ComplaintFeedbackType)

		// Edge case: ISP reports that the user marked a message as "not-spam"

		if complaint.ComplaintFeedbackType == "not-spam" {
			logger.Debug("Email marked as NOT spam")
			continue
		}

		// Standard complaint ("abuse", "fraud", or empty): immediately unsubscribe/suppress

		logger.Warn("Complaint", "id", complaint.FeedbackID)

		// Do something here...
	}

	return nil
}

func HandleBounceExample(ctx context.Context, bounce *SESBounce) error {

	for _, recipient := range bounce.BouncedRecipients {

		logger := slog.Default()
		logger = logger.With("email", recipient.EmailAddress)
		logger = logger.With("subtype", bounce.BounceSubType)
		logger = logger.With("diagnostic", recipient.DiagnosticCode)

		switch bounce.BounceType {

		case "Permanent":

			// Hard bounce (e.g., NoEmail, Suppressed).
			// Immediately suppress/unsubscribe this email address in your database.

			logger.Warn("permanent bounce detected, suppressing recipient", "status", recipient.Status, "feedbackId", bounce.FeedbackID)

			// Do something here

		case "Transient":

			// Soft bounce (e.g., MailboxFull, MessageTooLarge).
			// Usually safe to log and let your retry policy handle, unless it happens repeatedly.

			logger.Info("transient bounce detected")

		case "Undetermined":

			// The receiving ISP didn't provide enough info to classify the bounce.

			logger.Warn("undetermined bounce detected")

		default:
			logger.Warn("unknown bounce type")
		}
	}

	return nil
}
