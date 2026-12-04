package app

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/shaoao/timbre/internal/api"
)

var timestampLineRE = regexp.MustCompile(`^[\s\-–—•·*]*[\[\(]?(\d{1,2}:\d{2}(?::\d{2})?)[\]\)]?[\s:：\-–—、]*(.*)$`)

var markdownNoise = strings.NewReplacer(
	"**", "", "__", "", "`", "", "*", "",
	"###", "", "##", "", "#", "", ">", "",
)

// timelineFromShownotes turns the timestamps in a shownotes block into timed
// lines. Xiaoyuzhou does not expose a public transcript route, so the player
// follows this timeline instead and labels it honestly as 时间轴.
func timelineFromShownotes(text string, duration float64) []api.TranscriptLine {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if strings.TrimSpace(text) == "" {
		return nil
	}
	var lines []api.TranscriptLine
	cur := -1
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		m := timestampLineRE.FindStringSubmatch(line)
		if m == nil {
			if cur >= 0 {
				body := cleanTranscriptText(line)
				if body != "" {
					lines[cur].Text = strings.TrimSpace(lines[cur].Text + " " + body)
				}
			}
			continue
		}
		lines = append(lines, api.TranscriptLine{
			Start: parseClock(m[1]),
			Text:  cleanTranscriptText(m[2]),
		})
		cur = len(lines) - 1
	}
	if len(lines) >= 2 {
		return lines
	}
	// No timestamps: spread the shownotes paragraphs across the episode so
	// the list still follows the audio as a rough chapter outline.
	paragraphs := splitParagraphs(text)
	if len(paragraphs) == 0 {
		return nil
	}
	if len(paragraphs) > 80 {
		paragraphs = paragraphs[:80]
	}
	if duration <= 0 {
		duration = 600
	}
	out := make([]api.TranscriptLine, 0, len(paragraphs))
	for i, paragraph := range paragraphs {
		start := duration * float64(i) / float64(len(paragraphs))
		out = append(out, api.TranscriptLine{Start: start, Text: paragraph})
	}
	return out
}

func splitParagraphs(text string) []string {
	var out []string
	for _, block := range strings.Split(text, "\n") {
		block = cleanTranscriptText(block)
		if block == "" {
			continue
		}
		// Long paragraphs are split into sentences so the highlight can move.
		for _, sentence := range splitSentences(block) {
			if sentence != "" {
				out = append(out, sentence)
			}
		}
	}
	return out
}

func splitSentences(text string) []string {
	var out []string
	var b strings.Builder
	for _, r := range text {
		b.WriteRune(r)
		switch r {
		case '。', '！', '？', '.', '!', '?', '；', ';':
			if s := strings.TrimSpace(b.String()); s != "" {
				out = append(out, s)
			}
			b.Reset()
		}
	}
	if s := strings.TrimSpace(b.String()); s != "" {
		out = append(out, s)
	}
	return out
}

func cleanTranscriptText(text string) string {
	text = markdownNoise.Replace(text)
	text = strings.ReplaceAll(text, "\u00a0", " ")
	return strings.Join(strings.Fields(text), " ")
}

func parseClock(value string) float64 {
	parts := strings.Split(value, ":")
	seconds := 0.0
	for _, part := range parts {
		n, _ := strconv.Atoi(part)
		seconds = seconds*60 + float64(n)
	}
	return seconds
}

// transcriptIndexAt finds the line that is playing at pos.
func transcriptIndexAt(lines []api.TranscriptLine, pos float64) int {
	if len(lines) == 0 {
		return 0
	}
	idx := 0
	for i, line := range lines {
		if line.Start <= pos+0.25 {
			idx = i
		} else {
			break
		}
	}
	return idx
}
