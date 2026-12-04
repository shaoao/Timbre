package api

import (
	"encoding/json"
	"io"
	"net/http"
	"sort"
	"time"
)

// TranscriptLine is one timed line of an episode transcript.
type TranscriptLine struct {
	Start float64
	Text  string
}

// EpisodeTranscript asks the service for an episode's public transcript. The
// routes are not documented and currently answer 404 for every episode; the
// call is best-effort so a future server can light the subtitle panel up
// without another change here.
func (c *Client) EpisodeTranscript(eid, mediaID string) ([]TranscriptLine, bool) {
	if eid == "" {
		return nil, false
	}
	routes := []string{
		"https://api.xiaoyuzhoufm.com/v1/episode/transcript?eid=" + eid,
		"https://api.xiaoyuzhoufm.com/v1/episode/transcript?mediaId=" + mediaID,
		"https://api.xiaoyuzhoufm.com/v1/transcript?eid=" + eid,
	}
	for _, route := range routes {
		lines, ok := c.getTranscript(route)
		if ok && len(lines) > 0 {
			sort.SliceStable(lines, func(i, j int) bool { return lines[i].Start < lines[j].Start })
			return lines, true
		}
	}
	return nil, false
}

func (c *Client) getTranscript(url string) ([]TranscriptLine, bool) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, false
	}
	if token := Token(); token != "" {
		req.Header.Set("x-jike-access-token", token)
	}
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, false
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, false
	}
	return parseTranscript(raw)
}

// parseTranscript accepts the shapes a transcript could plausibly use, so a
// server change does not need a matching client release.
func parseTranscript(raw []byte) ([]TranscriptLine, bool) {
	var envelope struct {
		Data      json.RawMessage `json:"data"`
		Lines     json.RawMessage `json:"lines"`
		Segments  json.RawMessage `json:"segments"`
		Sentences json.RawMessage `json:"sentences"`
	}
	if json.Unmarshal(raw, &envelope) != nil {
		return nil, false
	}
	candidates := []json.RawMessage{envelope.Data, envelope.Lines, envelope.Segments, envelope.Sentences}
	for _, candidate := range candidates {
		if lines := decodeLines(candidate); len(lines) > 0 {
			return lines, true
		}
	}
	// A bare array of segments.
	lines := decodeLines(raw)
	return lines, len(lines) > 0
}

func decodeLines(raw json.RawMessage) []TranscriptLine {
	if len(raw) == 0 {
		return nil
	}
	var items []struct {
		Start    float64 `json:"start"`
		StartAt  float64 `json:"startAt"`
		Begin    float64 `json:"begin"`
		Time     float64 `json:"time"`
		Text     string  `json:"text"`
		Content  string  `json:"content"`
		Sentence string  `json:"sentence"`
	}
	if json.Unmarshal(raw, &items) != nil {
		// Maybe the array sits under a "transcript" key.
		var nested struct {
			Transcript json.RawMessage `json:"transcript"`
		}
		if json.Unmarshal(raw, &nested) != nil || len(nested.Transcript) == 0 {
			return nil
		}
		return decodeLines(nested.Transcript)
	}
	lines := make([]TranscriptLine, 0, len(items))
	for _, item := range items {
		text := item.Text
		if text == "" {
			text = item.Content
		}
		if text == "" {
			text = item.Sentence
		}
		if text == "" {
			continue
		}
		start := item.Start
		if start == 0 {
			start = item.StartAt
		}
		if start == 0 {
			start = item.Begin
		}
		if start == 0 {
			start = item.Time
		}
		lines = append(lines, TranscriptLine{Start: start, Text: text})
	}
	return lines
}
