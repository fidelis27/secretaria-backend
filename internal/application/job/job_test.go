package job

import (
	"testing"
)

func TestNewCreatesAValidJob(t *testing.T) {
	queuedJob, err := New("demo.log", map[string]string{"message": "hello"}, "correlation-1")
	if err != nil {
		t.Fatal(err)
	}
	if queuedJob.ID == "" {
		t.Fatal("job ID must be generated")
	}
	if queuedJob.Type != "demo.log" {
		t.Fatalf("unexpected job type: %q", queuedJob.Type)
	}
	if queuedJob.CorrelationID != "correlation-1" {
		t.Fatalf("unexpected correlation ID: %q", queuedJob.CorrelationID)
	}
	if len(queuedJob.Payload) == 0 {
		t.Fatal("payload must be serialized")
	}
}

func TestNewRejectsEmptyType(t *testing.T) {
	if _, err := New("  ", nil, ""); err != ErrTypeRequired {
		t.Fatalf("expected ErrTypeRequired, got %v", err)
	}
}
