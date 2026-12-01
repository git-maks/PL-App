package httpapi_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/git-maks/pl-app/apps/api/internal/app"
)

func TestEditionStationsAndPrintableQR(t *testing.T) {
	e := newEnv(t, false)
	loc, err := time.LoadLocation("Europe/Warsaw")
	if err != nil {
		t.Fatal(err)
	}
	tomorrow := e.svc.Now().In(loc).AddDate(0, 0, 1)
	e.mu.Lock()
	e.now = time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 10, 30, 0, 0, loc)
	e.mu.Unlock()
	admin := e.admin()
	player, _ := e.guest("Gracz")
	moderator, _ := e.guest("Moderator")
	const moderatorEmail = "moderator@pollub.test"
	var code map[string]any
	moderator.must("POST", "/auth/email/start", map[string]any{"email": moderatorEmail, "ageConfirmed": true}, &code)
	moderator.must("POST", "/auth/email/verify", map[string]any{"email": moderatorEmail, "code": code["devCode"]}, nil)

	nextDay := tomorrow.Format("2006-01-02")
	editionInput := app.EditionInput{Name: "Dzień Otwarty – nowa edycja", StartsAt: nextDay + "T09:00", EndsAt: nextDay + "T16:00"}
	if status, _ := player.do("POST", "/admin/events", editionInput, nil); status != 403 {
		t.Fatalf("participant edition creation: %d", status)
	}
	var edition app.Event
	admin.must("POST", "/admin/events", editionInput, &edition)
	eventPath := "/admin/events/" + edition.ID
	if edition.Status != "draft" || edition.Timezone != "Europe/Warsaw" {
		t.Fatalf("new edition: %+v", edition)
	}
	var before app.Event
	player.must("GET", "/events/active", nil, &before)
	if before.ID == edition.ID {
		t.Fatal("draft became visible as the active edition")
	}
	if status, _ := admin.do("PATCH", eventPath, map[string]string{"status": "active"}, nil); status != 400 {
		t.Fatalf("empty edition activation: %d", status)
	}

	faculty := "WM"
	details := app.StationDetails{
		Name: "Warsztat robotów", Kind: "workshop", Faculty: &faculty, Poi: "wm",
		Sessions: []app.StationSlotInput{{Room: "101", StartsAt: nextDay + "T10:00", EndsAt: nextDay + "T11:00"}},
	}
	if status, _ := player.do("POST", eventPath+"/stations", details, nil); status != 403 {
		t.Fatalf("participant station creation: %d", status)
	}
	var station, other app.Station
	admin.must("POST", eventPath+"/stations", details, &station)
	details.Name = "Warsztat pokazowy"
	admin.must("POST", eventPath+"/stations", details, &other)
	if len(station.Sessions) != 1 || station.ID == other.ID {
		t.Fatalf("unexpected station identity or schedule: %+v", station)
	}
	patchPath, posterPath := "/admin/stations/"+station.ID, fmt.Sprintf("/staff/stations/%s/poster", station.ID)
	var poster app.StationPoster
	admin.must("GET", posterPath, nil, &poster)
	if poster.Station.ID != station.ID || poster.EventName != edition.Name || poster.Payload == "" {
		t.Fatalf("draft poster metadata: %+v", poster)
	}

	scan := app.ScanRequest{Payload: poster.Payload}
	if status, problem := player.do("POST", "/scans", scan, nil); status != 400 || problem["code"] != "qr_invalid" {
		t.Fatalf("draft accepted scans: %d %v", status, problem)
	}

	slotID := station.Sessions[0].ID
	details.Name = "Warsztat robotów i automatyki"
	details.Sessions[0].ID = slotID
	details.Sessions[0].Room = "102"
	admin.must("PATCH", patchPath, app.StationPatch{Details: &details, StaffEmails: []string{moderatorEmail}}, &station)
	if len(station.Sessions) != 1 || station.Sessions[0].ID != slotID || station.Sessions[0].Room != "102" {
		t.Fatalf("edited schedule lost existing slot: %+v", station.Sessions)
	}
	// A typo must fail atomically instead of removing the verified assignment.
	if status, _ := admin.do("PATCH", patchPath, app.StationPatch{StaffEmails: []string{"unknown@pollub.test"}}, nil); status != 400 {
		t.Fatalf("unverified moderator assignment: %d", status)
	}
	var updated app.StationPoster
	moderator.must("GET", posterPath, nil, &updated)
	if updated.Payload != poster.Payload || updated.Station.Name != details.Name {
		t.Fatalf("editing changed the printed code or stale name: %+v", updated)
	}
	if status, _ := moderator.do("GET", "/staff/stations/"+other.ID+"/poster", nil, nil); status != 403 {
		t.Fatalf("moderator access to another station: %d", status)
	}
	var stationList []app.AdminStation
	admin.must("GET", eventPath+"/stations", nil, &stationList)
	var names []string
	for _, row := range stationList {
		if row.Station.ID == station.ID {
			names = row.StaffEmails
		}
	}
	if len(names) != 1 || names[0] != moderatorEmail {
		t.Fatalf("moderator list: %v", names)
	}

	admin.must("PATCH", eventPath, map[string]string{"status": "active"}, nil)
	e.advance(station.Sessions[0].ScanOpensAt.Sub(e.svc.Now()) - time.Minute)
	if status, p := player.do("POST", "/scans", scan, nil); status != 422 || p["code"] != "scan_window_closed" {
		t.Fatalf("scan before slot: %d %v", status, p)
	}
	e.advance(2 * time.Minute)
	player.must("POST", "/scans", scan, nil)
	archive := true
	admin.must("PATCH", patchPath, app.StationPatch{Archived: &archive, StaffEmails: []string{}}, nil)
	var agenda []app.Station
	player.must("GET", "/events/"+edition.ID+"/stations", nil, &agenda)
	if len(agenda) != 1 || agenda[0].ID != other.ID {
		t.Fatalf("archived station still in agenda: %+v", agenda)
	}
	if status, p := player.do("POST", "/scans", scan, nil); status != 422 || p["code"] != "scan_window_closed" {
		t.Fatalf("archived station accepted scans: %d %v", status, p)
	}
	archive = false
	admin.must("PATCH", patchPath, app.StationPatch{Archived: &archive}, nil)
	if status, _ := moderator.do("GET", posterPath, nil, nil); status != 403 {
		t.Fatalf("moderator retained access after removal: %d", status)
	}

	var later app.Event
	editionInput.Name = "Następna edycja"
	admin.must("POST", "/admin/events", editionInput, &later)
	details.Sessions[0].ID = ""
	var replacement app.Station
	admin.must("POST", "/admin/events/"+later.ID+"/stations", details, &replacement)
	var newPoster app.StationPoster
	admin.must("GET", "/staff/stations/"+replacement.ID+"/poster", nil, &newPoster)
	if newPoster.Payload == poster.Payload {
		t.Fatal("the station got the same code in both editions")
	}
	admin.must("PATCH", "/admin/events/"+later.ID, map[string]string{"status": "active"}, nil)
	if status, p := player.do("POST", "/scans", scan, nil); status != 400 || p["code"] != "qr_invalid" {
		t.Fatalf("old poster still active in a new edition: %d %v", status, p)
	}
	var history app.Analytics
	admin.must("GET", eventPath+"/analytics", nil, &history)
	if history.Scans != 1 {
		t.Fatalf("historical scans not preserved: %+v", history)
	}
}
