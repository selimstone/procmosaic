package collector

import "testing"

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
