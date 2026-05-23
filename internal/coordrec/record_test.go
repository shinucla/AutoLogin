package coordrec

import (
	"strings"
	"testing"
	"time"
)

func TestFormatTXT(t *testing.T) {
	out := FormatTXT(Coords{
		ChangeRealmX: 120,
		ChangeRealmY: 650,
		RealmSelection: []Point{
			{400, 280},
			{400, 320},
		},
		Characters: []Point{
			{512, 420},
			{512, 480},
		},
	}, time.Date(2026, 5, 22, 12, 0, 0, 0, time.UTC))

	if !strings.Contains(out, "change_realm_client_x=120") {
		t.Fatal("missing change realm")
	}
	if !strings.Contains(out, "realm_1_click_x=400") {
		t.Fatal("missing realm 1")
	}
	if !strings.Contains(out, "character_2_click_y=480") {
		t.Fatal("missing character 2")
	}
	if !strings.Contains(out, `"realm_click_x": 400`) {
		t.Fatal("missing json realm snippet")
	}
}
