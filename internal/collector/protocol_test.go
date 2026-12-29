package collector

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestRequestValidate(t *testing.T) {
	tests := []struct {
		name    string
		request Request
		wantErr bool
	}{
		{
			name: "status",
			request: Request{
				Version: ProtocolVersion, RequestID: "1", Operation: OperationStatus,
			},
		},
		{
			name: "process list",
			request: Request{
				Version: ProtocolVersion, RequestID: "2", Operation: OperationListProcesses,
			},
		},
		{
			name: "connection list with PID filter",
			request: Request{
				Version: ProtocolVersion, RequestID: "3", Operation: OperationListConnections, PID: 42,
			},
		},
		{
			name: "inspect process",
			request: Request{
				Version: ProtocolVersion, RequestID: "4", Operation: OperationInspectProcess, PID: 42,
			},
		},
		{
			name: "missing request ID",
			request: Request{
				Version: ProtocolVersion, Operation: OperationStatus,
			},
			wantErr: true,
		},
		{
			name: "unsupported version",
			request: Request{
				Version: 99, RequestID: "6", Operation: OperationStatus,
			},
			wantErr: true,
		},
		{
			name: "inspect requires PID",
			request: Request{
				Version: ProtocolVersion, RequestID: "7", Operation: OperationInspectProcess,
			},
			wantErr: true,
		},
		{
			name: "unknown operation",
			request: Request{
				Version: ProtocolVersion, RequestID: "8", Operation: Operation("process.kill"),
			},
			wantErr: true,
		},
		{
			name: "negative PID",
			request: Request{
				Version: ProtocolVersion, RequestID: "9", Operation: OperationListProcesses, PID: -1,
			},
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.request.Validate()
			if (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %t", err, test.wantErr)
			}
		})
	}
}

func TestRequestValidateRejectsPIDOnUnfilteredOperations(t *testing.T) {
	request := Request{
		Version: ProtocolVersion, RequestID: "10", Operation: OperationStatus, PID: 42,
	}
	if err := request.Validate(); err == nil {
		t.Fatal("Validate() should reject a PID filter for status")
	}
}

func TestResponsePreservesRawJSONData(t *testing.T) {
	response := Response{
		Version:   ProtocolVersion,
		RequestID: "response-1",
		Success:   true,
		Data:      []byte(`{"processes":[{"pid":42}]}`),
	}
	if err := response.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}

	encoded, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	if !bytes.Contains(encoded, []byte(`"data":{"processes":[{"pid":42}]}`)) {
		t.Fatalf("response data was not embedded as JSON: %s", encoded)
	}
	if bytes.Contains(encoded, []byte(`"coverage"`)) {
		t.Fatalf("response must not contain coverage: %s", encoded)
	}
}

func TestResponseValidateRequiresErrorOnFailure(t *testing.T) {
	response := Response{
		Version: ProtocolVersion, RequestID: "response-2", Success: false,
	}
	if err := response.Validate(); err == nil {
		t.Fatal("Validate() should require an error on failed responses")
	}
}
