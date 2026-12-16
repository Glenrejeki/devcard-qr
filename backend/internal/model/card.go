package model

import (
	"fmt"
	"strings"
	"time"
)

// DevCard represents a developer profile card persisted in SQLite.
type DevCard struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	Company   string    `json:"company"`
	Bio       string    `json:"bio"`
	Location  string    `json:"location"`
	Email     string    `json:"email"`
	Github    string    `json:"github"`
	Website   string    `json:"website"`
	LinkedIn  string    `json:"linkedin"`
	AvatarURL string    `json:"avatarUrl"`
	Skills    []string  `json:"skills"`
	Theme     string    `json:"theme"`
	QRMode    string    `json:"qrMode"` // "url" or "vcard"
	QRTarget  string    `json:"qrTarget"`
	Views     int       `json:"views"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Sanitize trims fields and applies safe defaults.
func (c *DevCard) Sanitize() {
	c.Name = strings.TrimSpace(c.Name)
	c.Role = strings.TrimSpace(c.Role)
	c.Company = strings.TrimSpace(c.Company)
	c.Bio = strings.TrimSpace(c.Bio)
	c.Location = strings.TrimSpace(c.Location)
	c.Email = strings.TrimSpace(c.Email)
	c.Github = strings.TrimPrefix(strings.TrimSpace(c.Github), "@")
	c.Website = strings.TrimSpace(c.Website)
	c.LinkedIn = strings.TrimSpace(c.LinkedIn)
	c.AvatarURL = strings.TrimSpace(c.AvatarURL)
	c.QRTarget = strings.TrimSpace(c.QRTarget)

	switch c.Theme {
	case "midnight", "cyber", "emerald", "paper":
	default:
		c.Theme = "midnight"
	}

	if c.QRMode != "vcard" && c.QRMode != "url" {
		c.QRMode = "url"
	}

	cleanSkills := make([]string, 0, len(c.Skills))
	seen := make(map[string]struct{})
	for _, s := range c.Skills {
		trimmed := strings.TrimSpace(s)
		if trimmed == "" {
			continue
		}
		key := strings.ToLower(trimmed)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		cleanSkills = append(cleanSkills, trimmed)
		if len(cleanSkills) >= 10 {
			break
		}
	}
	c.Skills = cleanSkills
}

// Validate checks required fields.
func (c *DevCard) Validate() error {
	if c.Name == "" {
		return fmt.Errorf("name is required")
	}
	if len(c.Name) > 80 {
		return fmt.Errorf("name must be 80 characters or fewer")
	}
	if len(c.Bio) > 280 {
		return fmt.Errorf("bio must be 280 characters or fewer")
	}
	return nil
}

// BuildVCard builds a standard vCard 3.0 payload for QR scanning or .vcf download.
func (c *DevCard) BuildVCard() string {
	var b strings.Builder
	b.WriteString("BEGIN:VCARD\r\n")
	b.WriteString("VERSION:3.0\r\n")
	b.WriteString(fmt.Sprintf("FN:%s\r\n", escapeVCard(c.Name)))
	if c.Company != "" {
		b.WriteString(fmt.Sprintf("ORG:%s\r\n", escapeVCard(c.Company)))
	}
	if c.Role != "" {
		b.WriteString(fmt.Sprintf("TITLE:%s\r\n", escapeVCard(c.Role)))
	}
	if c.Email != "" {
		b.WriteString(fmt.Sprintf("EMAIL;TYPE=INTERNET:%s\r\n", escapeVCard(c.Email)))
	}
	primaryURL := c.Website
	if primaryURL == "" && c.Github != "" {
		primaryURL = "https://github.com/" + c.Github
	}
	if primaryURL != "" {
		b.WriteString(fmt.Sprintf("URL:%s\r\n", escapeVCard(primaryURL)))
	}
	if c.Location != "" {
		b.WriteString(fmt.Sprintf("ADR;TYPE=WORK:;;%s;;;;\r\n", escapeVCard(c.Location)))
	}
	if c.Bio != "" {
		b.WriteString(fmt.Sprintf("NOTE:%s\r\n", escapeVCard(c.Bio)))
	}
	b.WriteString("END:VCARD\r\n")
	return b.String()
}

func escapeVCard(val string) string {
	r := strings.NewReplacer(
		`\`, `\\`,
		";", `\;`,
		",", `\,`,
		"\r\n", `\n`,
		"\n", `\n`,
	)
	return r.Replace(val)
}

// QRRequest defines the JSON payload for generating a QR code.
type QRRequest struct {
	Data   string `json:"data"`
	Size   int    `json:"size"`
	FG     string `json:"fg"`
	BG     string `json:"bg"`
	Format string `json:"format"`
}

// QRResponse returns a base64-encoded PNG data URL.
type QRResponse struct {
	DataURL string `json:"dataUrl"`
	Size    int    `json:"size"`
	Bytes   int    `json:"bytes"`
}

// RealtimeEvent represents a database mutation broadcast over SSE.
type RealtimeEvent struct {
	Type      string   `json:"type"` // card.created, card.updated, card.deleted, card.viewed
	Card      *DevCard `json:"card,omitempty"`
	CardID    string   `json:"cardId,omitempty"`
	Timestamp string   `json:"timestamp"`
}

// HealthResponse reports service health, database status, and runtime metadata.
type HealthResponse struct {
	Status          string `json:"status"`
	Service         string `json:"service"`
	Version         string `json:"version"`
	GoVersion       string `json:"goVersion"`
	Database        string `json:"database"`
	RealtimeClients int    `json:"realtimeClients"`
	UptimeSec       int64  `json:"uptimeSec"`
	Cards           int    `json:"cards"`
	Timestamp       string `json:"timestamp"`
}
