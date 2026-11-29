package relay

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/looplj/axonhub/llm"
	"github.com/looplj/axonhub/llm/httpclient"
	"github.com/looplj/axonhub/llm/streams"
	"github.com/looplj/axonhub/llm/transformer"
	"github.com/looplj/axonhub/llm/transformer/gemini"
	"github.com/tidwall/gjson"
)

func geminiResource(path string) (name, action string, ok bool) {
	_, resource, found := strings.Cut(path, "/models/")
	i := strings.LastIndexByte(resource, ':')
	if !found || i <= 0 {
		return "", "", false
	}
	name, action = resource[:i], resource[i+1:]
	return name, action, action == "generateContent" || action == "streamGenerateContent"
}

// Gateway group and upstream model names can themselves contain slashes and colons.
// The pinned transformer parses only the last URL segment and its first colon.
type geminiInbound struct{ *gemini.InboundTransformer }

func (t geminiInbound) TransformRequest(ctx context.Context, raw *httpclient.Request) (*llm.Request, error) {
	name, action, ok := geminiResource(raw.Path)
	if !ok {
		return nil, gemini.ErrInvalidRequestURL
	}
	input := *raw
	input.Path = "/models/selected:" + action
	req, err := t.InboundTransformer.TransformRequest(ctx, &input)
	if err != nil {
		return nil, err
	}
	if err := linkGeminiToolHistory(req.Messages, raw.Body); err != nil {
		return nil, err
	}
	req.Model = name
	return req, nil
}

// The inbound transformer guesses omitted result IDs using the last explicit
// call ID of that name. Recover the IDs supplied on the wire before matching.
func geminiResultIDs(body []byte) ([]string, error) {
	var history struct {
		Contents []struct {
			Parts []struct {
				FunctionResponse *struct{ ID string }
			}
		}
	}
	if err := json.Unmarshal(body, &history); err != nil {
		return nil, err
	}
	var ids []string
	for _, content := range history.Contents {
		for _, part := range content.Parts {
			if part.FunctionResponse != nil {
				ids = append(ids, part.FunctionResponse.ID)
			}
		}
	}
	return ids, nil
}

func linkGeminiToolHistory(messages []llm.Message, body []byte) error {
	var calls []*llm.ToolCall
	var results []*string
	callIDs := make(map[string]bool)
	for i := range messages {
		msg := &messages[i]
		for j := range msg.ToolCalls {
			call := &msg.ToolCalls[j]
			calls = append(calls, call)
			if call.ID != "" {
				callIDs[call.ID] = true
			}
		}
		if msg.ToolCallID != nil {
			results = append(results, msg.ToolCallID)
		}
	}
	if len(calls) == 0 {
		return nil
	}

	explicitResults := make(map[string]bool)
	if slices.ContainsFunc(results, func(id *string) bool { return *id != "" }) {
		ids, err := geminiResultIDs(body)
		if err != nil {
			return err
		}
		if len(ids) != len(results) {
			return errors.New("inconsistent Gemini function response history")
		}
		for i, id := range ids {
			*results[i] = id
			if id != "" {
				explicitResults[id] = true
			}
		}
	}

	// Explicit pairs are already linked. Match the remaining results by name,
	// consuming repeated calls in declaration order, including parallel calls.
	pending := make(map[string][]*llm.ToolCall)
	for i := range messages {
		msg := &messages[i]
		for j := range msg.ToolCalls {
			call := &msg.ToolCalls[j]
			if !explicitResults[call.ID] {
				name := call.Function.Name
				pending[name] = append(pending[name], call)
			}
		}
		if msg.ToolCallName == nil || msg.ToolCallID == nil || callIDs[*msg.ToolCallID] {
			continue
		}
		name := *msg.ToolCallName
		queue := pending[name]
		id := *msg.ToolCallID
		index := slices.IndexFunc(queue, func(call *llm.ToolCall) bool { return id == "" || call.ID == "" })
		if index < 0 {
			continue
		}
		call := queue[index]
		if call.ID == "" {
			call.ID = id
		}
		msg.ToolCallID = &call.ID
		if index == 0 {
			pending[name] = queue[1:]
		} else {
			pending[name] = slices.Delete(queue, index, index+1)
		}
	}

	// Use stable IDs across retries and later turns. Linked results share the
	// corresponding call's ID, including calls with no ID on either side.
	serial := 0
	for _, call := range calls {
		for call.ID == "" {
			serial++
			id := "call_gemini_" + strconv.Itoa(serial)
			if !callIDs[id] && !explicitResults[id] {
				call.ID = id
			}
		}
	}
	return nil
}

type geminiOutbound struct {
	transformer.Outbound
	query url.Values
}

func (t geminiOutbound) TransformRequest(ctx context.Context, req *llm.Request) (*httpclient.Request, error) {
	input := *req
	input.Model = url.PathEscape(req.Model)
	if req.RawRequest != nil {
		// The Gemini converter clears RawRequest.Query. Other attempts still own the original.
		raw := *req.RawRequest
		input.RawRequest = &raw
	}
	out, err := t.Outbound.TransformRequest(ctx, &input)
	if err == nil {
		out.Query = t.query
	}
	return out, err
}

func (t geminiOutbound) TransformResponse(ctx context.Context, raw *httpclient.Response) (*llm.Response, error) {
	response, err := t.Outbound.TransformResponse(ctx, raw)
	if err == nil && response != nil {
		adaptGeminiResponse(response, raw.Body, nil)
	}
	return response, err
}

func (t geminiOutbound) TransformStream(ctx context.Context, req *httpclient.Request, events streams.Stream[*httpclient.StreamEvent]) (streams.Stream[*llm.Response], error) {
	// Capture the raw frame as the transformer consumes it. Some sources
	// advance on Current, so reading Current again can skip the next frame.
	var current *httpclient.StreamEvent
	observed := streams.Map(events, func(event *httpclient.StreamEvent) *httpclient.StreamEvent {
		current = event
		return event
	})
	stream, err := t.Outbound.TransformStream(ctx, req, preserveDeliveryCapabilities(events, observed))
	if err != nil {
		return nil, err
	}
	toolCandidates := make(map[int]bool)
	return preserveDeliveryCapabilities(stream, streams.Map(stream, func(response *llm.Response) *llm.Response {
		if response != nil && response != llm.DoneResponse && current != nil {
			adaptGeminiResponse(response, current.Data, toolCandidates)
		}
		return response
	})), nil
}

func geminiPromptBlocked(data []byte) bool {
	reason := gjson.GetBytes(data, "promptFeedback.blockReason").String()
	return reason != "" && reason != "BLOCK_REASON_UNSPECIFIED"
}

// The pinned converter maps candidate finish reasons, but a blocked prompt has no candidates.
func carryGeminiPromptBlock(response *llm.Response, data []byte, streaming bool) {
	if len(response.Choices) != 0 || !geminiPromptBlocked(data) {
		return
	}
	reason := "content_filter"
	choice := llm.Choice{FinishReason: &reason}
	if streaming {
		choice.Delta = &llm.Message{}
	} else {
		choice.Message = &llm.Message{Role: "assistant"}
	}
	response.Choices = []llm.Choice{choice}
}

// The pinned converter encodes omitted args as "null" in both response modes.
// Only the provider's STOP after a tool call denotes a tool turn. Other
// provider finish reasons can also map to "stop" in the unified response.
func adaptGeminiResponse(response *llm.Response, data []byte, toolCandidates map[int]bool) {
	carryGeminiPromptBlock(response, data, toolCandidates != nil)
	for i := range response.Choices {
		choice := &response.Choices[i]
		msg := choice.Message
		if toolCandidates != nil {
			msg = choice.Delta
			if msg != nil && len(msg.ToolCalls) != 0 {
				toolCandidates[choice.Index] = true
			}
			if toolCandidates[choice.Index] && choice.FinishReason != nil && *choice.FinishReason == "stop" &&
				gjson.GetBytes(data, "candidates."+strconv.Itoa(i)+".finishReason").String() == "STOP" {
				reason := "tool_calls"
				choice.FinishReason = &reason
			}
		}
		if msg != nil {
			for j := range msg.ToolCalls {
				function := &msg.ToolCalls[j].Function
				if function.Arguments == "null" {
					function.Arguments = "{}"
				}
			}
		}
	}
}

// Gemini ends at EOF. Candidates may finish independently and usage can follow.
type geminiStreamState struct {
	finished map[int64]bool
	blocked  bool
}

func (s *geminiStreamState) inspect(format llm.APIFormat, event *httpclient.StreamEvent) (bool, error) {
	if format != llm.APIFormatGeminiContents || event == nil || len(event.Data) == 0 {
		return inspectStreamEvent(format, event)
	}
	root := gjson.ParseBytes(event.Data)
	if !gjson.ValidBytes(event.Data) || !root.IsObject() {
		return true, errors.New("invalid Gemini stream event")
	}
	if failure := root.Get("error"); failure.Exists() || event.Type == "error" {
		return true, &llm.ResponseError{StatusCode: int(failure.Get("code").Int()), Detail: llm.ErrorDetail{
			Message: failure.Get("message").String(), Type: failure.Get("status").String(), Code: failure.Get("code").String(),
		}}
	}
	if geminiPromptBlocked(event.Data) {
		s.blocked = true
	}
	for _, candidate := range root.Get("candidates").Array() {
		if !candidate.IsObject() {
			return true, errors.New("invalid Gemini stream candidate")
		}
		if s.finished == nil {
			s.finished = make(map[int64]bool)
		}
		index := candidate.Get("index").Int()
		reason := candidate.Get("finishReason").String()
		s.finished[index] = s.finished[index] || (reason != "" && reason != "FINISH_REASON_UNSPECIFIED")
	}
	return false, nil
}

func (s *geminiStreamState) complete() bool {
	for _, finished := range s.finished {
		if !finished {
			return false
		}
	}
	return s.blocked || len(s.finished) != 0
}
