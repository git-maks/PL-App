package app

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"math"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/git-maks/pl-app/apps/api/internal/game"
)

const editionTimezone = "Europe/Warsaw"
const localDateTime = "2006-01-02T15:04"

type EditionInput struct {
	Name     string `json:"name"`
	StartsAt string `json:"startsAt"`
	EndsAt   string `json:"endsAt"`
}

type StationDetails struct {
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Kind        string             `json:"kind"`
	Faculty     *string            `json:"faculty"`
	Poi         string             `json:"poi"`
	Sessions    []StationSlotInput `json:"sessions"`
}

type StationSlotInput struct {
	ID       string `json:"id"`
	Room     string `json:"room"`
	StartsAt string `json:"startsAt"`
	EndsAt   string `json:"endsAt"`
}

type AdminStation struct {
	Station     Station  `json:"station"`
	Archived    bool     `json:"archived"`
	StaffEmails []string `json:"staffEmails"`
}

func adminInputError(title string) *Error {
	return newErr(http.StatusBadRequest, "bad_request", title)
}

func validID(id string) bool {
	var value pgtype.UUID
	return id != "" && value.Scan(id) == nil && value.Valid && value.String() == id
}

// parseLocalTime rejects wall-clock times skipped at the spring clock change.
func parseLocalTime(value string, zone *time.Location) (time.Time, bool) {
	t, err := time.ParseInLocation(localDateTime, value, zone)
	return t, err == nil && t.Format(localDateTime) == value
}

func (s *Service) AdminEvents(ctx context.Context, user Me) ([]Event, error) {
	if user.Role != "admin" {
		return nil, ErrForbidden
	}
	rows, err := s.DB.Query(ctx, `select `+eventColumns+` from events order by starts_at desc, id`)
	if err != nil {
		return nil, wrap("list editions", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Event, error) { return scanEvent(row) })
}

func (s *Service) CreateEdition(ctx context.Context, user Me, input EditionInput) (Event, error) {
	if user.Role != "admin" {
		return Event{}, ErrForbidden
	}
	name := strings.TrimSpace(input.Name)
	if name == "" || utf8.RuneCountInString(name) > 120 {
		return Event{}, adminInputError("Podaj nazwę edycji (do 120 znaków).")
	}
	loc, err := time.LoadLocation(editionTimezone)
	if err != nil {
		return Event{}, err
	}
	start, startOK := parseLocalTime(input.StartsAt, loc)
	end, endOK := parseLocalTime(input.EndsAt, loc)
	if !startOK || !endOK || !start.Before(end) {
		return Event{}, adminInputError("Podaj początek i późniejszy koniec edycji.")
	}
	cfg, err := json.Marshal(s.Catalog.Archetypes.Defaults.Config)
	if err != nil {
		return Event{}, err
	}
	ev, err := scanEvent(s.DB.QueryRow(ctx, `insert into events (slug, name, starts_at, ends_at, timezone, config)
		values ('edycja-' || gen_random_uuid()::text, $1, $2, $3, $4, $5) returning `+eventColumns, name, start, end, editionTimezone, cfg))
	if err != nil {
		return ev, wrap("create edition", err)
	}
	s.audit(ctx, user.ID, "create_event", ev.ID, nil)
	return ev, nil
}

func (s *Service) SetEditionStatus(ctx context.Context, user Me, eventID, status string) (Event, error) {
	if user.Role != "admin" {
		return Event{}, ErrForbidden
	}
	if !validID(eventID) {
		return Event{}, ErrNotFound
	}
	if status != "active" && status != "finished" {
		return Event{}, ErrBadRequest
	}
	var ev Event
	err := s.tx(ctx, func(tx pgx.Tx) error {
		// Serialize activation with other activations and the CLI seed.
		if _, err := tx.Exec(ctx, `lock table events in share row exclusive mode`); err != nil {
			return err
		}
		var current string
		if err := tx.QueryRow(ctx, `select status from events where id = $1 for update`, eventID).Scan(&current); err != nil {
			if isNoRows(err) {
				return ErrNotFound
			}
			return err
		}
		if current != status {
			switch {
			case current == "draft" && status == "active":
				var hasStations bool
				err := tx.QueryRow(ctx, `select exists(select 1 from stations where event_id = $1 and not archived)`, eventID).Scan(&hasStations)
				if err != nil {
					return err
				}
				if !hasStations {
					return adminInputError("Dodaj co najmniej jedną stację przed uruchomieniem edycji.")
				}
				if _, err := tx.Exec(ctx, `update events set status = 'finished' where status = 'active'`); err != nil {
					return err
				}
			case current == "active" && status == "finished":
			default:
				return adminInputError("Ta zmiana statusu edycji jest już niedostępna.")
			}
		}
		var err error
		ev, err = scanEvent(tx.QueryRow(ctx, `update events set status = $2 where id = $1 returning `+eventColumns, eventID, status))
		return err
	})
	if err != nil {
		return ev, wrap("set edition status", err)
	}
	s.audit(ctx, user.ID, "event_status", ev.ID, map[string]any{"status": status})
	return ev, nil
}

func (s *Service) AdminStations(ctx context.Context, user Me, eventID string) ([]AdminStation, error) {
	if user.Role != "admin" {
		return nil, ErrForbidden
	}
	if !validID(eventID) {
		return nil, ErrNotFound
	}
	if _, err := s.eventByID(ctx, eventID); err != nil {
		return nil, err
	}
	stations, err := s.stations(ctx, eventID, true)
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.Query(ctx, `select ss.station_id::text, u.email::text from station_staff ss
		join users u on u.id = ss.user_id join stations st on st.id = ss.station_id
		where st.event_id = $1 and u.role in ('staff', 'admin') and u.email_verified_at is not null order by u.email`, eventID)
	if err != nil {
		return nil, wrap("list station moderators", err)
	}
	emails := map[string][]string{}
	defer rows.Close()
	for rows.Next() {
		var stationID, email string
		if err := rows.Scan(&stationID, &email); err != nil {
			return nil, err
		}
		emails[stationID] = append(emails[stationID], email)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	result := make([]AdminStation, 0, len(stations))
	for _, st := range stations {
		result = append(result, AdminStation{Station: st, Archived: st.archived, StaffEmails: append([]string{}, emails[st.ID]...)})
	}
	return result, nil
}

func (s *Service) CreateStation(ctx context.Context, user Me, eventID string, input StationDetails) (Station, error) {
	if user.Role != "admin" {
		return Station{}, ErrForbidden
	}
	if !validID(eventID) {
		return Station{}, ErrNotFound
	}
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return Station{}, err
	}
	var id string
	err := s.tx(ctx, func(tx pgx.Tx) error {
		ev, err := editableEdition(ctx, tx, eventID)
		if err != nil {
			return err
		}
		slots, err := s.validateStation(ev, input)
		if err != nil {
			return err
		}
		for _, slot := range slots {
			if slot.ID != "" {
				return ErrBadRequest
			}
		}
		defaultWeights := game.Vector{}
		for _, code := range game.Codes {
			defaultWeights[code] = 1.0 / float64(len(game.Codes))
		}
		weights, _ := json.Marshal(defaultWeights)
		err = tx.QueryRow(ctx, `insert into stations (event_id, slug, name, description, kind, faculty, poi, base_points, weights, qr_secret)
			values ($1, 'stacja-' || gen_random_uuid()::text, $2, $3, $4, $5, $6, $7, $8, $9) returning id::text`,
			eventID, strings.TrimSpace(input.Name), strings.TrimSpace(input.Description), input.Kind, input.Faculty, input.Poi,
			s.Catalog.Archetypes.Defaults.BasePoints, weights, secret).Scan(&id)
		if err != nil {
			return err
		}
		return saveStationSlots(ctx, tx, id, slots)
	})
	if err != nil {
		return Station{}, wrap("create station", err)
	}
	s.audit(ctx, user.ID, "create_station", id, map[string]any{"eventId": eventID})
	return s.station(ctx, id)
}

func editableEdition(ctx context.Context, tx pgx.Tx, id string) (Event, error) {
	ev, err := scanEvent(tx.QueryRow(ctx, `select `+eventColumns+` from events where id = $1 for share`, id))
	if isNoRows(err) {
		return ev, ErrNotFound
	}
	if err == nil && ev.Status == "finished" {
		return ev, adminInputError("Zakończoną edycję można przeglądać.")
	}
	return ev, err
}

func (s *Service) validateStation(ev Event, input StationDetails) ([]Session, error) {
	if strings.TrimSpace(input.Name) == "" || utf8.RuneCountInString(input.Name) > 120 || utf8.RuneCountInString(input.Description) > 1000 {
		return nil, adminInputError("Podaj nazwę stacji (do 120 znaków) i opis do 1000 znaków.")
	}
	switch input.Kind {
	case "workshop", "presentation", "show", "place":
	default:
		return nil, adminInputError("Wybierz rodzaj zajęć.")
	}
	if !s.Catalog.PoiIDs[input.Poi] || (input.Faculty != nil && !s.Catalog.FacultyCodes[*input.Faculty]) {
		return nil, adminInputError("Wybierz miejsce na mapie i wydział z listy.")
	}
	loc, err := time.LoadLocation(ev.Timezone)
	if err != nil {
		return nil, err
	}
	if len(input.Sessions) == 0 || len(input.Sessions) > 50 {
		return nil, adminInputError("Dodaj od 1 do 50 terminów zajęć.")
	}
	slots := make([]Session, 0, len(input.Sessions))
	seen := map[string]bool{}
	for _, in := range input.Sessions {
		if in.ID != "" {
			if !validID(in.ID) || seen[in.ID] {
				return nil, ErrBadRequest
			}
			seen[in.ID] = true
		}
		start, startOK := parseLocalTime(in.StartsAt, loc)
		end, endOK := parseLocalTime(in.EndsAt, loc)
		if !startOK || !endOK || !start.Before(end) || start.Before(ev.StartsAt) || end.After(ev.EndsAt) || utf8.RuneCountInString(in.Room) > 120 {
			return nil, adminInputError("Każdy termin musi mieścić się w godzinach edycji, a sala może mieć do 120 znaków.")
		}
		opens := end.Add(-10 * time.Minute)
		if opens.Before(start) {
			opens = start
		}
		slots = append(slots, Session{ID: in.ID, Room: strings.TrimSpace(in.Room), StartsAt: start, EndsAt: end,
			ScanOpensAt: opens, ScanClosesAt: end.Add(15 * time.Minute)})
	}
	return slots, nil
}

func saveStationSlots(ctx context.Context, tx pgx.Tx, stationID string, slots []Session) error {
	keep := make([]string, 0, len(slots))
	for _, slot := range slots {
		id := slot.ID
		if id == "" {
			err := tx.QueryRow(ctx, `insert into station_sessions (station_id, room, starts_at, ends_at, scan_opens_at, scan_closes_at)
				values ($1, $2, $3, $4, $5, $6) returning id::text`, stationID, slot.Room, slot.StartsAt, slot.EndsAt, slot.ScanOpensAt, slot.ScanClosesAt).Scan(&id)
			if err != nil {
				return err
			}
		} else {
			tag, err := tx.Exec(ctx, `update station_sessions set room = $3, starts_at = $4, ends_at = $5, scan_opens_at = $6, scan_closes_at = $7
				where id = $1 and station_id = $2`, id, stationID, slot.Room, slot.StartsAt, slot.EndsAt, slot.ScanOpensAt, slot.ScanClosesAt)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return adminInputError("Termin nie należy do tej stacji.")
			}
			if _, err := tx.Exec(ctx, `update session_reminders set notify_at = $2 where session_id = $1 and sent_at is null`,
				id, slot.StartsAt.Add(-reminderLead)); err != nil {
				return err
			}
		}
		keep = append(keep, id)
	}
	_, err := tx.Exec(ctx, `delete from station_sessions where station_id = $1 and not (id::text = any($2))`, stationID, keep)
	return err
}

func (s *Service) PatchStation(ctx context.Context, user Me, stationID string, p StationPatch) (Station, error) {
	if user.Role != "admin" {
		return Station{}, ErrForbidden
	}
	if !validID(stationID) {
		return Station{}, ErrNotFound
	}
	var weights []byte
	if p.Weights != nil {
		normalized := game.Vector{}
		sum := 0.0
		for k, v := range p.Weights {
			if !game.IsCode(k) || v < 0 {
				return Station{}, ErrBadRequest
			}
			sum += v
		}
		if sum <= 0 || math.IsInf(sum, 0) || math.IsNaN(sum) {
			return Station{}, ErrBadRequest
		}
		for k, v := range p.Weights {
			if v > 0 {
				normalized[k] = v / sum
			}
		}
		weights, _ = json.Marshal(normalized)
	}
	if p.BasePoints != nil && (*p.BasePoints < 1 || *p.BasePoints > 1000) {
		return Station{}, ErrBadRequest
	}
	err := s.tx(ctx, func(tx pgx.Tx) error {
		var eventID string
		if err := tx.QueryRow(ctx, `select event_id::text from stations where id = $1`, stationID).Scan(&eventID); err != nil {
			if isNoRows(err) {
				return ErrNotFound
			}
			return err
		}
		ev, err := editableEdition(ctx, tx, eventID)
		if err != nil {
			return err
		}
		// Lock the row even when this patch changes only moderators or session rows.
		if _, err := tx.Exec(ctx, `update stations set archived = coalesce($2, archived),
			manual_state = case when $2 then null else manual_state end,
			manual_until = case when $2 then null else manual_until end,
			base_points = coalesce($3, base_points), weights = coalesce($4, weights),
			team_min_members = case when $5::integer is null then team_min_members when $5 > 0 then $5 end
			where id = $1`, stationID, p.Archived, p.BasePoints, weights, p.TeamMinMembers); err != nil {
			return err
		}
		if p.Details != nil {
			d := *p.Details
			slots, err := s.validateStation(ev, d)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `update stations set name = $2, description = $3, kind = $4, faculty = $5, poi = $6 where id = $1`,
				stationID, strings.TrimSpace(d.Name), strings.TrimSpace(d.Description), d.Kind, d.Faculty, d.Poi); err != nil {
				return err
			}
			if err := saveStationSlots(ctx, tx, stationID, slots); err != nil {
				return err
			}
		}
		if p.StaffEmails != nil {
			return replaceStationModerators(ctx, tx, stationID, p.StaffEmails)
		}
		return nil
	})
	if err != nil {
		return Station{}, wrap("patch station", err)
	}
	s.audit(ctx, user.ID, "patch_station", stationID, nil)
	return s.station(ctx, stationID)
}

func replaceStationModerators(ctx context.Context, tx pgx.Tx, stationID string, emails []string) error {
	if len(emails) > 50 {
		return adminInputError("Jedna stacja może mieć do 50 moderatorów.")
	}
	normalized := make([]string, 0, len(emails))
	for _, raw := range emails {
		email, err := normalizeEmail(raw)
		if err != nil {
			return err
		}
		normalized = append(normalized, email)
	}
	rows, err := tx.Query(ctx, `select id::text, email::text from users
		where email::text = any($1) and email_verified_at is not null order by id for update`, normalized)
	if err != nil {
		return err
	}
	verified, err := pgx.CollectRows(rows, pgx.RowToStructByPos[struct{ ID, Email string }])
	if err != nil {
		return err
	}
	ids := make([]string, 0, len(verified))
	found := make(map[string]bool, len(verified))
	for _, account := range verified {
		found[account.Email] = true
		ids = append(ids, account.ID)
	}
	for _, email := range normalized {
		if !found[email] {
			return adminInputError("Brak zweryfikowanego konta dla adresu " + email + ".")
		}
	}
	if _, err := tx.Exec(ctx, `delete from station_staff where station_id = $1 and not (user_id::text = any($2))`, stationID, ids); err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := tx.Exec(ctx, `insert into station_staff (station_id, user_id) values ($1, $2) on conflict do nothing`, stationID, id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update users set role = 'staff' where id = $1 and role = 'participant'`, id); err != nil {
			return err
		}
	}
	return nil
}
