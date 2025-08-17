package types

import (
	"encoding/json"
	"testing"
	"time"
)

func TestAPIResponseSerialization(t *testing.T) {
	response := APIResponse{
		StatusCode: 200,
		Body:       `{"test": "data"}`,
		Headers:    map[string][]string{"Content-Type": {"application/json"}},
		Latency:    100 * time.Millisecond,
	}

	// Test JSON marshaling
	data, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("Failed to marshal APIResponse: %v", err)
	}

	// Test JSON unmarshaling
	var unmarshaled APIResponse
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Fatalf("Failed to unmarshal APIResponse: %v", err)
	}

	if unmarshaled.StatusCode != response.StatusCode {
		t.Errorf("StatusCode mismatch: got %d, want %d", unmarshaled.StatusCode, response.StatusCode)
	}

	if unmarshaled.Body != response.Body {
		t.Errorf("Body mismatch: got %s, want %s", unmarshaled.Body, response.Body)
	}
}

func TestComparisonResultSerialization(t *testing.T) {
	result := ComparisonResult{
		API1Response: APIResponse{
			StatusCode: 200,
			Body:       "response1",
			Latency:    100 * time.Millisecond,
		},
		API2Response: APIResponse{
			StatusCode: 200,
			Body:       "response2",
			Latency:    150 * time.Millisecond,
		},
		StatusMatch:      true,
		BodyMatch:        false,
		LatencyDiff:      -50 * time.Millisecond,
		LambdaProcessing: 5 * time.Millisecond,
		Timestamp:        time.Now(),
	}

	// Test JSON marshaling
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("Failed to marshal ComparisonResult: %v", err)
	}

	// Test JSON unmarshaling
	var unmarshaled ComparisonResult
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Fatalf("Failed to unmarshal ComparisonResult: %v", err)
	}

	if unmarshaled.StatusMatch != result.StatusMatch {
		t.Errorf("StatusMatch mismatch: got %v, want %v", unmarshaled.StatusMatch, result.StatusMatch)
	}

	if unmarshaled.BodyMatch != result.BodyMatch {
		t.Errorf("BodyMatch mismatch: got %v, want %v", unmarshaled.BodyMatch, result.BodyMatch)
	}
}
