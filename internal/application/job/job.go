package job

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
)

var ErrTypeRequired = errors.New("job type is required")

type Job struct {
	ID            string          `json:"id"`
	Type          string          `json:"type"`
	Payload       json.RawMessage `json:"payload"`
	CorrelationID string          `json:"correlationId,omitempty"`
	Attempt       int             `json:"attempt"`
}

func New(jobType string, payload any, correlationID string) (Job, error) {
	jobType = strings.TrimSpace(jobType)
	if jobType == "" {
		return Job{}, ErrTypeRequired
	}

	encodedPayload, err := json.Marshal(payload)
	if err != nil {
		return Job{}, err
	}

	return Job{
		ID:            newID(),
		Type:          jobType,
		Payload:       encodedPayload,
		CorrelationID: strings.TrimSpace(correlationID),
		Attempt:       0,
	}, nil
}

func newID() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		panic(err)
	}
	return hex.EncodeToString(bytes)
}
