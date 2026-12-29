// responses_probe exercises two independent Responses chains through a local
// Sprites gateway. Each chain uses a synthetic, read-only function.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type outputItem struct {
	Type      string `json:"type"`
	Name      string `json:"name"`
	CallID    string `json:"call_id"`
	Arguments string `json:"arguments"`
	Content   []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
}

type response struct {
	ID     string          `json:"id"`
	Model  string          `json:"model"`
	Status string          `json:"status"`
	Output []outputItem    `json:"output"`
	Usage  json.RawMessage `json:"usage"`
}

type modelCheck struct {
	model  string
	effort string
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: go run responses_probe.go GATEWAY ghq|commander")
		os.Exit(2)
	}
	gateway, err := url.Parse(strings.TrimRight(os.Args[1], "/"))
	if err != nil || gateway.Scheme != "http" || gateway.Host != "sprite.internal" ||
		gateway.User != nil || gateway.RawPath != "" || gateway.RawQuery != "" ||
		gateway.ForceQuery || gateway.Fragment != "" {
		fmt.Fprintln(os.Stderr, "expected a Sprites 2 local OpenAI gateway URL")
		os.Exit(2)
	}
	prefix := "/v1/gateway/openai/"
	connection := strings.TrimPrefix(gateway.Path, prefix)
	if !strings.HasPrefix(gateway.Path, prefix) || connection == "" || strings.ContainsAny(connection, "/.\\") {
		fmt.Fprintln(os.Stderr, "expected an OpenAI connector route")
		os.Exit(2)
	}
	gateway.Path += "/v1/responses"

	role := os.Args[2]
	var checks []modelCheck
	switch role {
	case "ghq":
		checks = []modelCheck{{"gpt-6.1-terra", "low"}, {"gpt-6.2-sol", "high"}}
	case "commander":
		checks = []modelCheck{{"gpt-6-luna", "low"}, {"gpt-6.2-sol", "medium"}}
	default:
		fmt.Fprintln(os.Stderr, "expected ghq or commander")
		os.Exit(2)
	}

	client := &http.Client{
		Transport: &http.Transport{},
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Timeout: 90 * time.Second,
	}
	defer client.CloseIdleConnections()

	for i, check := range checks {
		marker := fmt.Sprintf("%s-%d-SYNTHETIC", role, i+1)
		if err := runChain(client, gateway.String(), check, marker); err != nil {
			fmt.Fprintf(os.Stderr, "%s %s: %v\n", check.model, check.effort, err)
			os.Exit(1)
		}
	}
}

func runChain(client *http.Client, endpoint string, check modelCheck, marker string) error {
	instructions := "Call synthetic_marker when required. For the final answer, return the marker from its result."
	base := map[string]any{
		"model": check.model, "reasoning": map[string]string{"effort": check.effort},
		"service_tier": "default", "max_output_tokens": 2048, "instructions": instructions,
	}
	base["store"] = true
	base["input"] = "Call synthetic_marker, then report its result."
	base["tools"] = []any{map[string]any{
		"type": "function", "name": "synthetic_marker", "strict": true,
		"description": "Return a synthetic test marker.",
		"parameters":  objectSchema(map[string]any{}, []string{}),
	}}
	base["tool_choice"] = map[string]string{"type": "function", "name": "synthetic_marker"}
	base["parallel_tool_calls"] = false

	first, err := send(client, endpoint, check, "tool", base)
	if err != nil {
		return err
	}
	var callID string
	for _, item := range first.Output {
		if item.Type != "function_call" {
			continue
		}
		var args map[string]json.RawMessage
		if callID != "" || item.Name != "synthetic_marker" || item.CallID == "" ||
			json.Unmarshal([]byte(item.Arguments), &args) != nil || args == nil || len(args) != 0 {
			return errors.New("invalid synthetic function call")
		}
		callID = item.CallID
	}
	if callID == "" || first.ID == "" {
		return errors.New("missing function call or predecessor")
	}

	delete(base, "tools")
	delete(base, "tool_choice")
	delete(base, "parallel_tool_calls")
	base["store"] = false
	base["previous_response_id"] = first.ID
	base["input"] = []any{map[string]string{
		"type": "function_call_output", "call_id": callID, "output": marker,
	}}
	base["text"] = map[string]any{"format": map[string]any{
		"type": "json_schema", "name": "probe_result", "strict": true,
		"schema": objectSchema(map[string]any{"marker": map[string]string{"type": "string"}}, []string{"marker"}),
	}}
	final, err := send(client, endpoint, check, "result", base)
	if err != nil {
		return err
	}
	for _, item := range final.Output {
		for _, content := range item.Content {
			if item.Type != "message" || content.Type != "output_text" {
				continue
			}
			var result map[string]string
			if json.Unmarshal([]byte(content.Text), &result) != nil || len(result) != 1 || result["marker"] != marker {
				return errors.New("structured result did not match the chain marker")
			}
			fmt.Printf("%s %s marker verified\n", check.model, check.effort)
			return nil
		}
	}
	return errors.New("missing structured output")
}

func objectSchema(properties map[string]any, required []string) map[string]any {
	return map[string]any{
		"type": "object", "properties": properties, "required": required, "additionalProperties": false,
	}
}

func send(client *http.Client, endpoint string, check modelCheck, step string, payload map[string]any) (response, error) {
	var result response
	body, err := json.Marshal(payload)
	if err != nil {
		return result, err
	}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return result, errors.New("could not construct gateway request")
	}
	req.Header.Set("Content-Type", "application/json")
	start := time.Now()
	res, err := client.Do(req)
	if err != nil {
		return result, errors.New("gateway transport failed or timed out")
	}
	defer res.Body.Close()
	decoder := json.NewDecoder(io.LimitReader(res.Body, 1<<20))
	decodeErr := decoder.Decode(&result)
	fmt.Printf("%s %s %s HTTP %d in %s request_id=%q rpm=%q tpm=%q\n",
		check.model, check.effort, step, res.StatusCode, time.Since(start).Round(time.Millisecond),
		res.Header.Get("X-Request-Id"), res.Header.Get("X-RateLimit-Limit-Requests"),
		res.Header.Get("X-RateLimit-Limit-Tokens"))
	if res.StatusCode != http.StatusOK {
		return result, fmt.Errorf("gateway returned HTTP %d", res.StatusCode)
	}
	if decodeErr != nil {
		return result, errors.New("invalid gateway response JSON")
	}
	var reasoningItems int
	for _, item := range result.Output {
		if item.Type == "reasoning" {
			reasoningItems++
		}
	}
	fmt.Printf("resolved_model=%q status=%q reasoning_items=%d usage=%s\n",
		result.Model, result.Status, reasoningItems, result.Usage)
	if result.Status != "completed" {
		return result, fmt.Errorf("response status %q", result.Status)
	}
	return result, nil
}
