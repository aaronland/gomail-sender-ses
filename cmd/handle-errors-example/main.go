package main

// Lambda function to process SNS notifications for feedback events generated
// by the do-not-reply@sfomuseum.org SES identity. Currently this is a placeholder
// which doesn't take any action, pending determination of what action should be.

import (
	"context"
	"encoding/json/v2"
	"log/slog"

	"github.com/aaronland/gomail-sender-ses/v2/aws/lambda"
	"github.com/aws/aws-lambda-go/events"
	aws_lambda "github.com/aws/aws-lambda-go/lambda"
)

func handler(ctx context.Context, snsEvent events.SNSEvent) error {

	for _, record := range snsEvent.Records {

		var ev *lambda.SESEvent

		err := json.Unmarshal([]byte(record.SNS.Message), &ev)

		if err != nil {
			slog.Error("Failed to unmarshal SNS message", "error", err)
			return err
		}

		ev_type := ev.EventType

		if ev_type == "" {
			ev_type = ev.NotificationType
		}

		switch ev_type {
		case "Bounce":

			err := lambda.HandleBounceExample(ctx, ev.Bounce)

			if err != nil {
				slog.Error("Failed to handle bounced message", "error", err)
			}

		case "Complaint":

			err := lambda.HandleComplaintExample(ctx, ev.Complaint)

			if err != nil {
				slog.Error("Failed to handle message complaint", "error", err)
			}

		default:
			slog.Warn("Unhandled event type", "type", ev.EventType, "message", record.SNS.Message)
		}
	}

	return nil
}

func main() {

	aws_lambda.Start(handler)
}
