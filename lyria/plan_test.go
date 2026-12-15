package lyria

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// lyria4GeneratedPlan is lyria-4's text for a fresh 60-second take (2026-12-16), escaping included.
const lyria4GeneratedPlan = "# City Lights\n&gt; This is an atmospheric liquid drum and bass track in D minor at 174 BPM.\n&gt; is_full_song: false\n&gt; duration_secs: 60\n&gt; bpm: 174\n\n## Intro\n\n&gt; Atmospheric pads swell.\n\n## Verse\n\n&gt; The female lead vocalist delivers smooth phrasing.\n\nCity lights are fading slow\nI keep the tempo low\n\n## Chorus\n\n&gt; The energy lifts.\n\nStay with me until the morning\nStay with me, the night is calling\n\n## Outro\n\n&gt; The drums recede."

// lyria4EditPlan is lyria-4's text for an edit of that take that rewrote the Chorus.
const lyria4EditPlan = "# City Lights\n&gt; Make the female vocals clearer in the chorus.\n&gt; chunk_mask: COPY [0:00.0-0:28.5], EDIT [0:28.5-0:47.1], COPY [0:47.1-1:00.3]\n&gt; is_full_song: true\n\n## Intro\n\n&gt; No change.\n\n## Verse\n\n&gt; No change.\n\n&lt;unchanged_lyrics&gt;\n\n## Instrumental\n\n&gt; No change.\n\n## Chorus\n\n&gt; Make the lead vocal clearer.\n\nStay\nwith me\nuntil the morning\n\n## Outro\n\n&gt; No change."

func TestParseSongPlanReadsAGeneratedTake(t *testing.T) {
	plan, ok := ParseSongPlan(lyria4GeneratedPlan)
	require.True(t, ok)

	assert.Equal(t, "City Lights", plan.Title)
	assert.Equal(t, "This is an atmospheric liquid drum and bass track in D minor at 174 BPM.", plan.Description)
	secs, ok := plan.DurationSeconds()
	assert.True(t, ok)
	assert.Equal(t, 60.0, secs)
	bpm, ok := plan.BPM()
	assert.True(t, ok)
	assert.Equal(t, 174.0, bpm)
	full, ok := plan.IsFullSong()
	assert.True(t, ok)
	assert.False(t, full)
	assert.Empty(t, plan.Spans)

	require.Len(t, plan.Sections, 4)
	assert.Equal(t, []string{"Intro", "Verse", "Chorus", "Outro"}, []string{plan.Sections[0].Name, plan.Sections[1].Name, plan.Sections[2].Name, plan.Sections[3].Name})
	assert.Equal(t, "The female lead vocalist delivers smooth phrasing.", plan.Sections[1].Direction)
	assert.Equal(t, []string{"City lights are fading slow", "I keep the tempo low"}, plan.Sections[1].Lyrics)
	assert.Empty(t, plan.Sections[0].Lyrics)
}

func TestParseSongPlanReadsAnEdit(t *testing.T) {
	plan, ok := ParseSongPlan(lyria4EditPlan)
	require.True(t, ok)

	assert.Equal(t, []PlanSpan{
		{Edited: false, Start: 0, End: 28500 * time.Millisecond},
		{Edited: true, Start: 28500 * time.Millisecond, End: 47100 * time.Millisecond},
		{Edited: false, Start: 47100 * time.Millisecond, End: 60300 * time.Millisecond},
	}, plan.Spans)
	require.Len(t, plan.Sections, 5)
	assert.True(t, plan.Sections[1].LyricsUnchanged, "<unchanged_lyrics> marks the kept words")
	assert.Empty(t, plan.Sections[1].Lyrics)
	assert.Equal(t, "No change.", plan.Sections[2].Direction)
	assert.Equal(t, []string{"Stay", "with me", "until the morning"}, plan.Sections[3].Lyrics)
}

// TestParseSongPlanLeavesOtherShapesAlone pins the fallback: lyria-3.5's score and empty text are
// not plans, so callers keep reading them the old way.
func TestParseSongPlanLeavesOtherShapesAlone(t *testing.T) {
	for _, text := range []string{"", "[[A0]]\n[[B1]]\n[:] sung line", "# Title only"} {
		_, ok := ParseSongPlan(text)
		assert.False(t, ok, "%q", text)
	}
}

func TestParseClockRejectsMalformedTimes(t *testing.T) {
	for _, s := range []string{"", "12", "0:60.0", "a:00", "1:2:3:4"} {
		_, ok := parseClock(s)
		assert.False(t, ok, "%q", s)
	}
	d, ok := parseClock("1:02:03.5")
	assert.True(t, ok)
	assert.Equal(t, time.Hour+2*time.Minute+3500*time.Millisecond, d)
}
