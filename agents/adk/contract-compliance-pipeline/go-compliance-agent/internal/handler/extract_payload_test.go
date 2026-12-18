package handler

import "testing"

func TestExtractContractPayloadAcceptsV1AndLegacyParts(t *testing.T) {
	contract := map[string]interface{}{"case_id": "case-1"}

	cases := []struct {
		name string
		part Part
	}{
		{"v1.0 data part", Part{Data: contract, MediaType: "application/json"}},
		{"v1.0 text part", Part{Text: `{"case_id":"case-1"}`}},
		{"v0.3 kind data", Part{Kind: "data", Data: contract}},
		{"v0.3 type data", Part{Type: "data", Data: contract}},
		{"v0.3 kind text", Part{Kind: "text", Text: `{"case_id":"case-1"}`}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, rpcErr := extractContractPayload(Message{Parts: []Part{tc.part}})
			if rpcErr != nil {
				t.Fatalf("unexpected error: %+v", rpcErr)
			}
			if got["case_id"] != "case-1" {
				t.Fatalf("expected case_id case-1, got %v", got["case_id"])
			}
		})
	}
}

func TestExtractContractPayloadRejectsNonDataParts(t *testing.T) {
	msg := Message{Parts: []Part{{Kind: "file", URL: "gs://bucket/contract.pdf"}}}
	if _, rpcErr := extractContractPayload(msg); rpcErr == nil || rpcErr.Code != -32602 {
		t.Fatalf("expected -32602 for a message without a data part, got %+v", rpcErr)
	}
}
