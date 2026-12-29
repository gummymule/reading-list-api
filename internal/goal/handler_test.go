package goal

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"reading-list-api/internal/auth"
	"reading-list-api/internal/database"
	"reading-list-api/internal/database/dbtest"
)

func TestReadingGoalCountsRequestedYear(t *testing.T) {
	db, err := database.New(dbtest.URL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	dbtest.AddUser(t, db, "u1")

	token, err := auth.GenerateToken("u1")
	if err != nil {
		t.Fatal(err)
	}

	// Returning year+1 shows which year the handler passed.
	mux := http.NewServeMux()
	NewHandler(NewRepository(db), func(userID string, year int) int {
		if userID != "u1" {
			t.Errorf("counted books for %q, want u1", userID)
		}
		return year + 1
	}).RegisterRoutes(mux)

	thisYear := time.Now().Year()

	// The cases run in order: each PATCH sets the target the next GET reads.
	for _, tc := range []struct {
		name, method, path, body string
		year, target             int
	}{
		{"patch year", "PATCH", "/api/reading-goal", `{"year":2024,"target":12}`, 2024, 12},
		{"get year", "GET", "/api/reading-goal?year=2024", "", 2024, 12},
		{"patch default year", "PATCH", "/api/reading-goal", `{"target":5}`, thisYear, 5},
		{"get default year", "GET", "/api/reading-goal", "", thisYear, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			req.AddCookie(&http.Cookie{Name: "auth_token", Value: token})
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
			}

			var body struct {
				Data map[string]int `json:"responseData"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}

			want := map[string]int{"year": tc.year, "target": tc.target, "current": tc.year + 1}
			if !reflect.DeepEqual(body.Data, want) {
				t.Errorf("data = %v, want %v", body.Data, want)
			}
		})
	}
}
