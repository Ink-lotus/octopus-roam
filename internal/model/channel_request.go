package model

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// 未传拼接方式的探测请求按新渠道处理。显式 false 来自尚未改址的旧渠道。
func (request *ChannelFetchModelRequest) UnmarshalJSON(data []byte) error {
	var wire struct {
		Channel struct {
			ChannelConfig
			MergeV1Path *bool `json:"merge_v1_path"`
		} `json:"channel"`
		Key string `json:"key"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	request.Channel, request.Key = wire.Channel.ChannelConfig, wire.Key
	if wire.Channel.MergeV1Path == nil {
		request.Channel.MergeV1Path = (ChannelConfig{}).MergeV1ForBaseURL(request.Channel.BaseURL)
	} else {
		request.Channel.MergeV1Path = *wire.Channel.MergeV1Path
	}
	return nil
}

// UnmarshalJSON records whether optional channel fields were submitted so an
// update can preserve the stored value when an older caller omits a new field.
func (request *ChannelSaveRequest) UnmarshalJSON(data []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil || fields == nil {
		if err == nil {
			err = fmt.Errorf("request must be a JSON object")
		}
		return err
	}
	present := false
	if raw, ok := fields["cooldown_rules"]; ok {
		present = true
		if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			return fmt.Errorf("%w: cooldown_rules must be an array", ErrInvalidCooldownRule)
		}
		if _, err := ValidateCooldownRulesJSON(raw); err != nil {
			return err
		}
	}
	stripResponsesHistoryPresent := false
	if _, ok := fields["strip_responses_history"]; ok {
		stripResponsesHistoryPresent = true
	}
	_, customHeaderModelOnlyPresent := fields["custom_header_model_only"]
	type plainChannelSaveRequest ChannelSaveRequest
	var decoded plainChannelSaveRequest
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*request = ChannelSaveRequest(decoded)
	request.CooldownRulesPresent = present
	request.StripResponsesHistoryPresent = stripResponsesHistoryPresent
	request.CustomHeaderModelOnlyPresent = customHeaderModelOnlyPresent
	return nil
}
