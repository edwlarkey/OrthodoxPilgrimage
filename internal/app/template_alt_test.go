package app

import (
	"database/sql"
	"strings"
	"testing"

	sqlcdb "github.com/edwlarkey/orthodoxpilgrimage/internal/db/sqlc"
	"github.com/edwlarkey/orthodoxpilgrimage/internal/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChurchDetail_ImageWithoutAltTextUsesChurchName(t *testing.T) {
	tmplMgr, err := ui.NewTemplateManager()
	require.NoError(t, err)
	ts, err := tmplMgr.Get("church-detail")
	require.NoError(t, err)

	data := ChurchWithRelics{
		Type: "church",
		Church: sqlcdb.GetChurchBySlugRow{
			Name: "St. John the Baptist",
		},
		Images: []sqlcdb.Image{
			{
				ID:      1,
				Url:     "https://example.com/church.jpg",
				AltText: sql.NullString{Valid: false},
			},
		},
	}

	var buf strings.Builder
	err = ts.ExecuteTemplate(&buf, "church-detail", data)
	require.NoError(t, err)
	html := buf.String()

	assert.NotContains(t, html, "{$.")
	assert.Contains(t, html, `alt="St. John the Baptist"`)
}

func TestSaintDetail_ImageWithoutAltTextUsesSaintName(t *testing.T) {
	tmplMgr, err := ui.NewTemplateManager()
	require.NoError(t, err)
	ts, err := tmplMgr.Get("saint-detail")
	require.NoError(t, err)

	data := SaintWithType{
		Type: "saint",
		Saint: sqlcdb.Saint{
			Name: "Saint Seraphim of Sarov",
		},
		Images: []sqlcdb.Image{
			{
				ID:      2,
				Url:     "https://example.com/saint.jpg",
				AltText: sql.NullString{Valid: false},
			},
		},
	}

	var buf strings.Builder
	err = ts.ExecuteTemplate(&buf, "saint-detail", data)
	require.NoError(t, err)
	html := buf.String()

	assert.NotContains(t, html, "{$.")
	assert.Contains(t, html, `alt="Saint Seraphim of Sarov"`)
}
