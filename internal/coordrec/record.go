package coordrec

import (
	"fmt"
	"strings"
	"time"

	"github.com/shin/autologin/internal/config"
)

const (
	defaultWaitSec    = 6
	defaultRealmSlots = 3
	defaultCharSlots  = 10
)

// Coords holds recorded client-area click positions.
type Coords struct {
	ChangeRealmX   int
	ChangeRealmY   int
	RealmSelection []Point
	Characters     []Point
}

type Point struct {
	X int
	Y int
}

// FormatTXT renders coords for coords.txt.
func FormatTXT(c Coords, recordedAt time.Time) string {
	var b strings.Builder
	b.WriteString("# AutoLogin coordinate recording\n")
	b.WriteString(fmt.Sprintf("# Recorded: %s\n", recordedAt.Format(time.RFC3339)))
	b.WriteString("# Client-area pixels from top-left of the WoW window.\n")
	b.WriteString("# Copy values into config.json.\n\n")

	b.WriteString("[ui]\n")
	b.WriteString(fmt.Sprintf("change_realm_client_x=%d\n", c.ChangeRealmX))
	b.WriteString(fmt.Sprintf("change_realm_client_y=%d\n\n", c.ChangeRealmY))

	b.WriteString("[realm_selection]\n")
	for i, p := range c.RealmSelection {
		b.WriteString(fmt.Sprintf("realm_%d_click_x=%d\n", i+1, p.X))
		b.WriteString(fmt.Sprintf("realm_%d_click_y=%d\n", i+1, p.Y))
	}

	b.WriteString("\n[characters]\n")
	for i, p := range c.Characters {
		b.WriteString(fmt.Sprintf("character_%d_click_x=%d\n", i+1, p.X))
		b.WriteString(fmt.Sprintf("character_%d_click_y=%d\n", i+1, p.Y))
	}

	b.WriteString("\n# --- config.json snippet (example server) ---\n")
	b.WriteString(fmt.Sprintf(`"ui": {
  "change_realm_client_x": %d,
  "change_realm_client_y": %d
},
"servers": [
  {
    "name": "Realm1",
    "realm_click_x": %d,
    "realm_click_y": %d,
    "characters": [
`, c.ChangeRealmX, c.ChangeRealmY, firstX(c.RealmSelection), firstY(c.RealmSelection)))
	for i, p := range c.Characters {
		comma := ","
		if i == len(c.Characters)-1 {
			comma = ""
		}
		b.WriteString(fmt.Sprintf("      { \"name\": \"Char%d\", \"click_x\": %d, \"click_y\": %d }%s\n", i+1, p.X, p.Y, comma))
	}
	b.WriteString("    ]\n  }\n]\n")
	return b.String()
}

func firstX(pts []Point) int {
	if len(pts) == 0 {
		return 0
	}
	return pts[0].X
}

func firstY(pts []Point) int {
	if len(pts) == 0 {
		return 0
	}
	return pts[0].Y
}

// Run records coordinates using the platform recorder implementation.
func Run(cfg *config.Config, outputPath string) error {
	return runPlatform(cfg, outputPath, defaultWaitSec, defaultRealmSlots, defaultCharSlots)
}
