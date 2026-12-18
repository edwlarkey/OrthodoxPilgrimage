package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"log/slog"
	"strings"
	"unicode/utf8"

	sqlcdb "github.com/edwlarkey/orthodoxpilgrimage/internal/db/sqlc"
)

const (
	maxTitleLen       = 60
	maxDescriptionLen = 160
)

type PageMetadata struct {
	Title          string
	Description    string
	Canonical      string
	OGImage        string
	OGType         string
	StructuredData template.HTML
}

type PageData struct {
	Metadata   PageMetadata
	Content    any
	RelicTypes []sqlcdb.RelicType
}

func (a *Application) getBaseMetadata(rPath string) PageMetadata {
	return PageMetadata{
		Title:       "Orthodox Pilgrimage - Map of Saints' Relics in North America",
		Description: "Discover and venerate the sacred relics of Orthodox Saints across North America. An interactive map of holy sites, monasteries, and cathedrals.",
		Canonical:   "https://orthodoxpilgrimage.com" + rPath,
		OGType:      "website",
	}
}

func churchPageTitle(name, city, state string) string {
	var candidates []string
	if city != "" && state != "" {
		candidates = append(candidates, fmt.Sprintf("%s Relics in %s, %s", name, city, state))
	}
	if city != "" {
		candidates = append(candidates, fmt.Sprintf("%s Relics, %s", name, city))
	}
	candidates = append(candidates, fmt.Sprintf("%s Relics", name))
	for _, title := range candidates {
		if utf8.RuneCountInString(title) <= maxTitleLen {
			return title
		}
	}
	// The church name itself is longer than 53 characters, so "{name} Relics"
	// cannot fit in 60 characters.
	return candidates[len(candidates)-1]
}

func saintPageTitle(name string) string {
	candidates := []string{
		fmt.Sprintf("Relics of %s: Where to Venerate", name),
		fmt.Sprintf("Relics of %s", name),
	}
	for _, title := range candidates {
		if utf8.RuneCountInString(title) <= maxTitleLen {
			return title
		}
	}
	// The saint name itself is longer than 50 characters, so "Relics of {name}"
	// cannot fit in 60 characters.
	return candidates[len(candidates)-1]
}

func churchPageDescription(name, city, state string, saintNames []string) string {
	var description string
	if len(saintNames) == 0 {
		description = fmt.Sprintf("Visit %s in %s, %s for veneration and prayer.",
			name, city, state)
	} else {
		description = fmt.Sprintf("Venerate the relics of %s at %s in %s, %s.",
			strings.Join(saintNames, ", "), name, city, state)
	}
	return truncateAtWord(description, maxDescriptionLen)
}

func saintPageDescription(name string) string {
	description := fmt.Sprintf("Find churches and holy sites housing the sacred relics of %s for veneration and pilgrimage.", name)
	return truncateAtWord(description, maxDescriptionLen)
}

func truncateAtWord(s string, max int) string {
	runes := []rune(s)
	if max <= 0 {
		return ""
	}
	if len(runes) <= max {
		return s
	}
	ellipsis := "..."
	limit := max - len([]rune(ellipsis))
	if limit < 1 {
		return string(runes[:max])
	}
	cut := strings.TrimRight(string(runes[:limit]), " \t")
	if i := strings.LastIndexAny(cut, " \t"); i > 0 {
		cut = strings.TrimRight(cut[:i], " \t,;:.-")
	}
	return cut + ellipsis
}

func (a *Application) getChurchMetadata(c sqlcdb.GetChurchBySlugRow, relics []sqlcdb.ListRelicsForChurchRow) PageMetadata {
	var saintNames []string
	for _, r := range relics {
		saintNames = append(saintNames, r.Name)
	}

	title := churchPageTitle(c.Name, c.City, c.StateProvince)
	description := churchPageDescription(c.Name, c.City, c.StateProvince, saintNames)

	canonical := fmt.Sprintf("https://orthodoxpilgrimage.com/churches/%s", c.Slug)

	ogImage := "https://orthodoxpilgrimage.com/static/og-image.jpg"
	images, _ := a.DB.ListImagesForChurch(context.Background(), sql.NullInt64{Int64: c.ID, Valid: true})
	for _, img := range images {
		if img.IsPrimary.Bool {
			ogImage = img.Url
			break
		}
	}
	if ogImage == "https://orthodoxpilgrimage.com/static/og-image.jpg" && len(images) > 0 {
		ogImage = images[0].Url
	}

	return PageMetadata{
		Title:          title,
		Description:    description,
		Canonical:      canonical,
		OGImage:        ogImage,
		OGType:         "place",
		StructuredData: a.generateChurchJSONLD(c, relics),
	}
}

func (a *Application) getSaintMetadata(s sqlcdb.Saint) PageMetadata {
	title := saintPageTitle(s.Name)
	description := saintPageDescription(s.Name)

	canonical := fmt.Sprintf("https://orthodoxpilgrimage.com/%s", s.Slug)

	ogImage := "https://orthodoxpilgrimage.com/static/og-image.jpg"
	images, _ := a.DB.ListImagesForSaint(context.Background(), sql.NullInt64{Int64: s.ID, Valid: true})
	for _, img := range images {
		if img.IsPrimary.Bool {
			ogImage = img.Url
			break
		}
	}
	if ogImage == "https://orthodoxpilgrimage.com/static/og-image.jpg" && len(images) > 0 {
		ogImage = images[0].Url
	}

	return PageMetadata{
		Title:          title,
		Description:    description,
		Canonical:      canonical,
		OGImage:        ogImage,
		OGType:         "profile",
		StructuredData: a.generateSaintJSONLD(s),
	}
}

func (a *Application) generateChurchJSONLD(c sqlcdb.GetChurchBySlugRow, relics []sqlcdb.ListRelicsForChurchRow) template.HTML {
	var saintNames []string
	for _, r := range relics {
		saintNames = append(saintNames, r.Name)
	}

	type ldAddress struct {
		Type            string `json:"@type"`
		StreetAddress   string `json:"streetAddress"`
		AddressLocality string `json:"addressLocality"`
		AddressRegion   string `json:"addressRegion"`
		AddressCountry  string `json:"addressCountry"`
	}

	type ldGeo struct {
		Type      string  `json:"@type"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	}

	type ldPlace struct {
		Context     string    `json:"@context"`
		Type        string    `json:"@type"`
		Name        string    `json:"name"`
		Address     ldAddress `json:"address"`
		Geo         ldGeo     `json:"geo"`
		URL         string    `json:"url"`
		Description string    `json:"description"`
	}

	data := ldPlace{
		Context: "https://schema.org",
		Type:    "Place",
		Name:    c.Name,
		Address: ldAddress{
			Type:            "PostalAddress",
			StreetAddress:   c.AddressText,
			AddressLocality: c.City,
			AddressRegion:   c.StateProvince,
			AddressCountry:  c.CountryCode,
		},
		Geo: ldGeo{
			Type:      "GeoCoordinates",
			Latitude:  c.Latitude,
			Longitude: c.Longitude,
		},
		URL:         fmt.Sprintf("https://orthodoxpilgrimage.com/churches/%s", c.Slug),
		Description: fmt.Sprintf("Church housing the relics of: %s", strings.Join(saintNames, ", ")),
	}

	b, err := json.Marshal(data)
	if err != nil {
		slog.Error("Error marshaling JSON-LD", "error", err)
		return ""
	}

	return template.HTML(fmt.Sprintf("<script type=\"application/ld+json\">\n%s\n</script>", string(b))) // nolint:gosec // G203: b is produced by json.Marshal which is safe for HTML embedding
}

func (a *Application) generateSaintJSONLD(s sqlcdb.Saint) template.HTML {
	type ldPerson struct {
		Context     string `json:"@context"`
		Type        string `json:"@type"`
		Name        string `json:"name"`
		URL         string `json:"url"`
		Description string `json:"description"`
	}

	data := ldPerson{
		Context:     "https://schema.org",
		Type:        "Person",
		Name:        s.Name,
		URL:         fmt.Sprintf("https://orthodoxpilgrimage.com/%s", s.Slug),
		Description: s.Description.String,
	}

	b, err := json.Marshal(data)
	if err != nil {
		slog.Error("Error marshaling JSON-LD", "error", err)
		return ""
	}

	return template.HTML(fmt.Sprintf("<script type=\"application/ld+json\">\n%s\n</script>", string(b))) // nolint:gosec // G203: b is produced by json.Marshal which is safe for HTML embedding
}

func (a *Application) getChurchesDirectoryMetadata() PageMetadata {
	return PageMetadata{
		Title:       "Directory of Churches - Orthodox Pilgrimage",
		Description: "A complete list of Orthodox churches and monasteries housing sacred relics in North America.",
		Canonical:   "https://orthodoxpilgrimage.com/churches/",
		OGType:      "website",
	}
}

func (a *Application) getSaintsDirectoryMetadata() PageMetadata {
	return PageMetadata{
		Title:       "Directory of Saints - Orthodox Pilgrimage",
		Description: "Discover Orthodox Saints whose sacred relics are available for veneration across North America.",
		Canonical:   "https://orthodoxpilgrimage.com/saints/",
		OGType:      "website",
	}
}

func getNotFoundMetadata() PageMetadata {
	return PageMetadata{
		Title:       "Page not found - Orthodox Pilgrimage",
		Description: "This page does not exist. Use the map or the church and saint directories to continue.",
		OGType:      "website",
	}
}
