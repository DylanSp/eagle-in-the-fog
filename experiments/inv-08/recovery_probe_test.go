package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const simulatedGateway = "http://sprite.internal/v1/gateway/openai/fixture/v1/responses"

type simulatedTransport func(*http.Request) (*http.Response, error)

func (transport simulatedTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

type toolReceipt struct {
	Operation string `json:"operation"`
	Result    string `json:"result"`
}

func TestRecoverAfterInterruptedToolExchange(t *testing.T) {
	for _, failure := range []string{"missing predecessor", "timeout"} {
		t.Run(failure, func(t *testing.T) {
			// The file represents both the synthetic durable effect and its receipt.
			// The operation identity belongs to the harness and survives new model call IDs.
			ledger := filepath.Join(t.TempDir(), "operation.json")
			operation := "synthetic-participant/cycle-1/tool-1"
			effects := 0
			applyTool := func() toolReceipt {
				t.Helper()
				file, err := os.OpenFile(ledger, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
				if errors.Is(err, os.ErrExist) {
					data, readErr := os.ReadFile(ledger)
					if readErr != nil {
						t.Fatal(readErr)
					}
					var receipt toolReceipt
					if err := json.Unmarshal(data, &receipt); err != nil || receipt.Operation != operation {
						t.Fatalf("invalid durable receipt: %v", err)
					}
					return receipt
				}
				if err != nil {
					t.Fatal(err)
				}
				receipt := toolReceipt{Operation: operation, Result: "RECOVERED_MARKER"}
				if err := json.NewEncoder(file).Encode(receipt); err != nil {
					file.Close()
					t.Fatal(err)
				}
				if err := file.Close(); err != nil {
					t.Fatal(err)
				}
				effects++
				return receipt
			}

			firstReceipt := applyTool()
			testModel := modelCheck{"gpt-6-luna", "low"}
			calls := 0
			client := &http.Client{Transport: simulatedTransport(func(request *http.Request) (*http.Response, error) {
				calls++
				if request.URL.String() != simulatedGateway || request.Header.Get("Authorization") != "" {
					t.Fatalf("unexpected destination or credential on request %d", calls)
				}
				var payload map[string]any
				if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
					t.Fatal(err)
				}
				switch calls {
				case 1:
					if payload["previous_response_id"] != "resp_fixture" {
						t.Fatal("expected the original continuation")
					}
					if failure == "timeout" {
						return nil, os.ErrDeadlineExceeded
					}
					return fixtureResponse(404, `{"error":{"code":"previous_response_not_found"}}`), nil
				case 2:
					if _, exists := payload["previous_response_id"]; exists {
						t.Fatal("recovery reused unavailable provider state")
					}
					if !strings.Contains(payload["input"].(string), firstReceipt.Result) {
						t.Fatal("fresh request did not include the local receipt")
					}
					return fixtureResponse(200, `{"model":"gpt-6-luna","status":"completed"}`), nil
				default:
					t.Fatal("unexpected request")
					return nil, nil
				}
			})}

			_, err := send(client, simulatedGateway, testModel, "interrupted", map[string]any{
				"previous_response_id": "resp_fixture",
				"input": []map[string]string{{
					"type": "function_call_output", "call_id": "call_fixture", "output": firstReceipt.Result,
				}},
			})
			if err == nil {
				t.Fatal("expected interrupted continuation to fail")
			}

			// Simulate restarting with only the participant's durable receipt.
			recovered := applyTool()
			_, err = send(client, simulatedGateway, testModel, "fresh", map[string]any{
				"model": testModel.model, "store": false,
				"instructions": "Finish the synthetic task using the durable tool result.",
				"input":        "The local tool receipt reports: " + recovered.Result,
			})
			if err != nil || recovered != firstReceipt || effects != 1 || calls != 2 {
				t.Fatalf("recovery error=%v receipt=%+v effects=%d calls=%d", err, recovered, effects, calls)
			}
		})
	}
}

func fixtureResponse(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}
}
