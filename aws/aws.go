// Package aws provides types for decoding AWS Lambda S3, SNS and SQS events into a common
// form, where each record carries the S3 entity that triggered it.
package aws

import (
	"encoding/json/v2"
	"errors"

	aws_events "github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/aws/arn"
)

// Record is a single event record. S3 is always populated; SNS and SQS are only populated
// when the S3 event was delivered via an SNS topic or SQS queue respectively.
type Record struct {
	// EventSource is the AWS event source, for example "aws:s3".
	EventSource string
	// EventSourceArn is the ARN of the S3 bucket, SNS topic or SQS queue that emitted the event.
	EventSourceArn string
	// AWSRegion is the AWS region the event originated in.
	AWSRegion string
	// S3 is the S3 entity (bucket and object) the event refers to.
	S3 aws_events.S3Entity
	// SQS is the originating SQS message, if the event was delivered by SQS.
	SQS aws_events.SQSMessage
	// SNS is the originating SNS entity, if the event was delivered by SNS.
	SNS aws_events.SNSEntity
}

// Event is an incoming S3 event, which may have been delivered directly, wrapped in an SNS
// notification or wrapped in an SQS message. Its UnmarshalJSON method normalizes all three forms.
type Event struct {
	// Records are the normalized event records.
	Records []Record
}

// eventType identifies the delivery mechanism of an incoming event.
type eventType int

// Event source types, as determined by getEventType.
const (
	// unknownEventType is returned for an unrecognized event source.
	unknownEventType eventType = iota
	// s3EventType is an S3 event delivered directly ("aws:s3").
	s3EventType
	// snsEventType is an S3 event wrapped in an SNS notification ("aws:sns").
	snsEventType
	// sqsEventType is an S3 event wrapped in an SQS message ("aws:sqs").
	sqsEventType
)

// UnmarshalJSON decodes 'data' as an S3, SNS or SQS event, as determined by the EventSource of its
// first record, and populates event.Records. SNS messages and SQS bodies are themselves decoded as S3 events.
// Data with an unrecognized event source is ignored and no error is returned. An error is returned
// if the data, SNS message or SQS body cannot be decoded.
func (event *Event) UnmarshalJSON(data []byte) error {
	var err error

	switch event.getEventType(data) {
	case s3EventType:
		s3Event := &aws_events.S3Event{}
		err = json.Unmarshal(data, s3Event)

		if err == nil {
			return event.mapS3EventRecords(s3Event)
		}

	case snsEventType:
		snsEvent := &aws_events.SNSEvent{}
		err = json.Unmarshal(data, snsEvent)

		if err == nil {
			return event.mapSNSEventRecords(snsEvent)
		}

	case sqsEventType:
		sqsEvent := &aws_events.SQSEvent{}
		err = json.Unmarshal(data, sqsEvent)

		if err == nil {
			return event.mapSQSEventRecords(sqsEvent)
		}
	}

	return err
}

// mapS3EventRecords populates event.Records from the records of a directly delivered S3 event.
func (event *Event) mapS3EventRecords(s3Event *aws_events.S3Event) error {
	event.Records = make([]Record, 0)

	for _, s3Record := range s3Event.Records {
		event.Records = append(event.Records, Record{
			EventSource:    s3Record.EventSource,
			EventSourceArn: s3Record.S3.Bucket.Arn,
			AWSRegion:      s3Record.AWSRegion,
			S3:             s3Record.S3,
		})
	}

	return nil
}

// mapSNSEventRecords populates event.Records by decoding each SNS message as an S3 event.
func (event *Event) mapSNSEventRecords(snsEvent *aws_events.SNSEvent) error {
	event.Records = make([]Record, 0)

	for _, snsRecord := range snsEvent.Records {
		// decode sns message to s3 event
		s3Event := &aws_events.S3Event{}
		err := json.Unmarshal([]byte(snsRecord.SNS.Message), s3Event)
		if err != nil {
			//return errors.Wrap(err, "Failed to decode sns message to an S3 event")
			return err
		}

		if len(s3Event.Records) == 0 {
			return errors.New("SNS s3 event records is empty")
		}

		for _, s3Record := range s3Event.Records {
			topicArn, err := arn.Parse(snsRecord.SNS.TopicArn)
			if err != nil {
				return err
			}

			event.Records = append(event.Records, Record{
				EventSource:    snsRecord.EventSource,
				EventSourceArn: snsRecord.SNS.TopicArn,
				AWSRegion:      topicArn.Region,
				SNS:            snsRecord.SNS,
				S3:             s3Record.S3,
			})
		}
	}

	return nil
}

// mapSQSEventRecords populates event.Records by decoding each SQS message body as an S3 event.
func (event *Event) mapSQSEventRecords(sqsEvent *aws_events.SQSEvent) error {
	event.Records = make([]Record, 0)

	for _, sqsRecord := range sqsEvent.Records {

		// decode sqs body to s3 event
		s3Event := &aws_events.S3Event{}
		err := json.Unmarshal([]byte(sqsRecord.Body), s3Event)
		if err != nil {
			return errors.New("Failed to decode sqs body to an S3 event")
		}

		if len(s3Event.Records) == 0 {
			return errors.New("SQS s3 event records is empty")
		}

		for _, s3Record := range s3Event.Records {
			event.Records = append(event.Records, Record{
				EventSource:    sqsRecord.EventSource,
				EventSourceArn: sqsRecord.EventSourceARN,
				AWSRegion:      sqsRecord.AWSRegion,
				SQS:            sqsRecord,
				S3:             s3Record.S3,
			})
		}
	}

	return nil
}

// getEventType inspects the EventSource (or eventSource) of the first record in 'data' and returns
// the corresponding eventType. 'data' is assumed to contain at least one record.
func (event *Event) getEventType(data []byte) eventType {
	temp := make(map[string]any)

	err := json.Unmarshal(data, &temp)
	
	if  err != nil {
		return unknownEventType
	}

	recordsList, _ := temp["Records"].([]any)

	if len(recordsList) == 0 {
		return unknownEventType
	}

	record, _ := recordsList[0].(map[string]any)

	var eventSource string

	if es, ok := record["EventSource"].(string); ok {
		eventSource = es
	} else if es, ok := record["eventSource"].(string); ok {
		eventSource = es
	}

	switch eventSource {
	case "aws:s3":
		return s3EventType
	case "aws:sns":
		return snsEventType
	case "aws:sqs":
		return sqsEventType
	}

	return unknownEventType
}
