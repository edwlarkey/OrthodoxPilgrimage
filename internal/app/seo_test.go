package app

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChurchPageTitle_PrefersCityAndState(t *testing.T) {
	title := churchPageTitle("Saint Sava Monastery", "Libertyville", "IL")
	assert.Equal(t, "Saint Sava Monastery Relics in Libertyville, IL", title)
	assert.LessOrEqual(t, utf8.RuneCountInString(title), maxTitleLen)
	assert.Contains(t, title, "Relics")
}

func TestChurchPageTitle_DropsStateKeepsCity(t *testing.T) {
	title := churchPageTitle("Holy Theotokos Iveron Russian Orthodox Church", "Kailua", "HI")
	assert.Equal(t, "Holy Theotokos Iveron Russian Orthodox Church Relics, Kailua", title)
	assert.Equal(t, maxTitleLen, utf8.RuneCountInString(title))
}

func TestChurchPageTitle_DropsLocationWhenLong(t *testing.T) {
	title := churchPageTitle("Holy Virgin Cathedral Joy of All Who Sorrow", "San Francisco", "CA")
	assert.Equal(t, "Holy Virgin Cathedral Joy of All Who Sorrow Relics", title)
	assert.LessOrEqual(t, utf8.RuneCountInString(title), maxTitleLen)
	assert.Contains(t, title, "Relics")
}

func TestChurchPageTitle_LongNameExceedsLimit(t *testing.T) {
	// Reason: the church name is longer than 53 characters, so "{name} Relics"
	// cannot fit in 60 characters.
	name := strings.Repeat("A", 70)
	title := churchPageTitle(name, "City", "ST")
	assert.Equal(t, name+" Relics", title)
	assert.Contains(t, title, "Relics")
	assert.Greater(t, utf8.RuneCountInString(title), maxTitleLen)
}

func TestSaintPageTitle_PrefersWhereToVenerate(t *testing.T) {
	title := saintPageTitle("Saint Anna")
	assert.Equal(t, "Relics of Saint Anna: Where to Venerate", title)
	assert.LessOrEqual(t, utf8.RuneCountInString(title), maxTitleLen)
}

func TestSaintPageTitle_DropsSuffixWhenLong(t *testing.T) {
	title := saintPageTitle("Saint John of Shanghai and San Francisco")
	assert.Equal(t, "Relics of Saint John of Shanghai and San Francisco", title)
	assert.LessOrEqual(t, utf8.RuneCountInString(title), maxTitleLen)
}

func TestSaintPageTitle_LongNameExceedsLimit(t *testing.T) {
	// Reason: the saint name is longer than 50 characters, so "Relics of {name}"
	// cannot fit in 60 characters.
	name := strings.Repeat("B", 70)
	title := saintPageTitle(name)
	assert.Equal(t, "Relics of "+name, title)
	assert.Contains(t, title, "Relics")
	assert.Greater(t, utf8.RuneCountInString(title), maxTitleLen)
}

func TestTruncateAtWord_ShortStringUnchanged(t *testing.T) {
	assert.Equal(t, "short description", truncateAtWord("short description", 160))
}

func TestTruncateAtWord_CutsAtWordBoundary(t *testing.T) {
	original := "Venerate the relics of Saint One, Saint Two at Holy Transfiguration in Livonia, MI."
	got := truncateAtWord(original, 50)
	assert.LessOrEqual(t, utf8.RuneCountInString(got), 50)
	assert.True(t, strings.HasSuffix(got, "..."))
	assertNotCutMidWord(t, original, got)
}

func TestTruncateAtWord_NoSpaceFallsBackToHardCut(t *testing.T) {
	got := truncateAtWord("abcdefghijklmnopqrstuvwxyz", 20)
	assert.Equal(t, "abcdefghijklmnopq...", got)
	assert.Equal(t, 20, utf8.RuneCountInString(got))
}

func TestChurchPageDescription_TruncatesAtWord(t *testing.T) {
	saints := []string{
		"Saint One the Wonderworker of a Very Long Place",
		"Saint Two the Great Martyr and Confessor",
		"Saint Three of the Distant Monastery",
		"Saint Four the Theologian",
		"Saint Five the Righteous",
	}
	got := churchPageDescription("Holy Transfiguration Orthodox Church", "Livonia", "MI", saints)
	assert.LessOrEqual(t, utf8.RuneCountInString(got), maxDescriptionLen)
	original := "Venerate the relics of " + strings.Join(saints, ", ") +
		" at Holy Transfiguration Orthodox Church in Livonia, MI."
	assertNotCutMidWord(t, original, got)
}

func TestDataJSONTitlesMeetSEORules(t *testing.T) {
	raw, err := dataFile.ReadFile("data/data.json")
	require.NoError(t, err)

	var data DataFile
	require.NoError(t, json.Unmarshal(raw, &data))

	seen := make(map[string]string)
	var longTitles []string

	check := func(kind, slug, title string) {
		t.Helper()
		assert.Contains(t, title, "Relics", "%s %s title %q", kind, slug, title)
		if prev, ok := seen[title]; ok {
			t.Errorf("duplicate title %q for %s and %s %s", title, prev, kind, slug)
		}
		seen[title] = kind + " " + slug
		n := utf8.RuneCountInString(title)
		if n > maxTitleLen {
			longTitles = append(longTitles, kind+" "+slug)
		}
	}

	for _, c := range data.Churches {
		check("church", c.Slug, churchPageTitle(c.Name, c.City, c.StateProvince))
	}
	for _, s := range data.Saints {
		check("saint", s.Slug, saintPageTitle(s.Name))
	}

	if len(longTitles) > 0 {
		t.Errorf("titles over %d characters: %s", maxTitleLen, strings.Join(longTitles, ", "))
	}
}

func assertNotCutMidWord(t *testing.T, original, truncated string) {
	t.Helper()
	if !strings.HasSuffix(truncated, "...") {
		assert.Equal(t, original, truncated)
		return
	}
	prefix := strings.TrimSuffix(truncated, "...")
	require.True(t, strings.HasPrefix(original, prefix), "truncated text %q is not a prefix of %q", prefix, original)
	rest := original[len(prefix):]
	if rest == "" {
		return
	}
	r, _ := utf8.DecodeRuneInString(rest)
	assert.True(t, unicode.IsSpace(r) || unicode.IsPunct(r), "description ends in the middle of a word: %q", truncated)
}
