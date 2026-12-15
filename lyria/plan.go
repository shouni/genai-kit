package lyria

import (
	"html"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// SongPlan is lyria-4's account of the song it made, read from Track.SungLyrics.
//
// lyria-4 answers every generation and every edit with a Markdown plan beside the audio (measured
// 2026-12-16): a "# Title" line, a block of "> " lines (a prose description, then "key: value"
// fields such as is_full_song, duration_secs, bpm and, on an edit, chunk_mask), and one "## Section"
// per part, each with a "> " direction and the lyric lines it planned to sing. It is the model's
// plan, not a transcription: it tells which lines the model meant to sing and, after an edit,
// which spans it rewrote.
type SongPlan struct {
	Title string
	// Description is the prose of the header block, its "key: value" lines removed.
	Description string
	// Fields are the header's "key: value" lines as written ("duration_secs" → "60").
	Fields map[string]string
	// Spans is the chunk_mask of an edit: which spans were copied from the earlier take and which
	// were rewritten, in order. Empty on a fresh generation.
	Spans    []PlanSpan
	Sections []PlanSection
}

// PlanSection is one "## Name" part of a SongPlan.
type PlanSection struct {
	Name string
	// Direction is the section's "> " text (on an edit, "No change." for an untouched section).
	Direction string
	// Lyrics are the lyric lines planned for the section, in order. An edit writes
	// "<unchanged_lyrics>" for a section whose words it kept; that sets LyricsUnchanged instead.
	Lyrics          []string
	LyricsUnchanged bool
}

// PlanSpan is one span of an edit's chunk_mask.
type PlanSpan struct {
	// Edited is true for an EDIT span, false for a COPY span.
	Edited     bool
	Start, End time.Duration
}

// DurationSeconds returns the header's duration_secs, if present and numeric.
func (p SongPlan) DurationSeconds() (float64, bool) {
	return p.number("duration_secs")
}

// BPM returns the header's bpm, if present and numeric.
func (p SongPlan) BPM() (float64, bool) {
	return p.number("bpm")
}

// IsFullSong returns the header's is_full_song flag, if present.
func (p SongPlan) IsFullSong() (value, ok bool) {
	v, ok := p.Fields["is_full_song"]
	if !ok {
		return false, false
	}
	b, err := strconv.ParseBool(v)
	return b, err == nil
}

func (p SongPlan) number(key string) (float64, bool) {
	v, ok := p.Fields[key]
	if !ok {
		return 0, false
	}
	f, err := strconv.ParseFloat(v, 64)
	return f, err == nil
}

// unchangedLyricsMarker is what an edit writes in place of a section's lyrics it kept.
const unchangedLyricsMarker = "<unchanged_lyrics>"

// planFieldLine matches a header "key: value" line (lower-case snake_case key, as lyria-4 writes them).
var planFieldLine = regexp.MustCompile(`^([a-z][a-z0-9_]*):\s*(.*)$`)

// ParseSongPlan reads lyria-4's Markdown plan. ok is false when the text has no "## " section,
// which is also how lyria-3.5's [[B1]] score and an empty string come out: callers can fall back to
// treating the text the old way.
//
// The API escapes ">" and "<" as HTML entities inside the text, so the text is unescaped first.
func ParseSongPlan(text string) (plan SongPlan, ok bool) {
	text = html.UnescapeString(strings.ReplaceAll(text, "\r\n", "\n"))
	var description []string
	var current *PlanSection
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		switch {
		case line == "":
			continue
		case strings.HasPrefix(line, "## "):
			plan.Sections = append(plan.Sections, PlanSection{Name: strings.TrimSpace(line[3:])})
			current = &plan.Sections[len(plan.Sections)-1]
		case strings.HasPrefix(line, "# ") && current == nil && plan.Title == "":
			plan.Title = strings.TrimSpace(line[2:])
		case strings.HasPrefix(line, ">"):
			quoted := strings.TrimSpace(strings.TrimPrefix(line, ">"))
			if current != nil {
				current.Direction = joinNonEmpty(current.Direction, quoted)
				continue
			}
			if m := planFieldLine.FindStringSubmatch(quoted); m != nil {
				if plan.Fields == nil {
					plan.Fields = map[string]string{}
				}
				plan.Fields[m[1]] = strings.TrimSpace(m[2])
				continue
			}
			description = append(description, quoted)
		case current != nil && line == unchangedLyricsMarker:
			current.LyricsUnchanged = true
		case current != nil:
			current.Lyrics = append(current.Lyrics, line)
		}
	}
	if len(plan.Sections) == 0 {
		return SongPlan{}, false
	}
	plan.Description = strings.Join(description, " ")
	plan.Spans = parseChunkMask(plan.Fields["chunk_mask"])
	return plan, true
}

// chunkMaskSpan matches one "COPY [0:00.0-0:28.5]" / "EDIT [0:28.5-0:47.1]" entry.
var chunkMaskSpan = regexp.MustCompile(`(COPY|EDIT)\s*\[\s*([0-9:.]+)\s*-\s*([0-9:.]+)\s*\]`)

func parseChunkMask(mask string) []PlanSpan {
	var spans []PlanSpan
	for _, m := range chunkMaskSpan.FindAllStringSubmatch(mask, -1) {
		start, okStart := parseClock(m[2])
		end, okEnd := parseClock(m[3])
		if !okStart || !okEnd {
			continue
		}
		spans = append(spans, PlanSpan{Edited: m[1] == "EDIT", Start: start, End: end})
	}
	return spans
}

// parseClock reads "M:SS.s" (or "H:MM:SS.s") as a duration.
func parseClock(s string) (time.Duration, bool) {
	parts := strings.Split(s, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, false
	}
	var total float64
	for i, part := range parts {
		v, err := strconv.ParseFloat(part, 64)
		if err != nil || v < 0 || (i > 0 && v >= 60) {
			return 0, false
		}
		total = total*60 + v
	}
	return time.Duration(total * float64(time.Second)), true
}

func joinNonEmpty(a, b string) string {
	switch {
	case a == "":
		return b
	case b == "":
		return a
	}
	return a + " " + b
}
