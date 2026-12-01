package scrapers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestGetSemestersPaginatesArchive(t *testing.T) {
	var pages []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("offset")
		pages = append(pages, page)
		if got := r.URL.Query().Get("max"); got != "100" {
			t.Errorf("max = %q, want 100", got)
		}
		w.Header().Set("Content-Type", "application/json")
		// Short pages must not stop discovery: the upstream may cap page size.
		switch page {
		case "1":
			fmt.Fprint(w, `[{"code":"202612","description":"2026-2027 Medicine"},{"code":"202602","description":"2026-2027 Winter"}]`)
		case "2":
			fmt.Fprint(w, `[{"code":"202602","description":"2026-2027 Winter"},{"code":"202504","description":"2025-2026 MI Summer (View Only)"}]`)
		case "3":
			fmt.Fprint(w, `[{"code":"200504","description":"2005-2006 Marine Inst Summer (View Only)"},{"code":"200201","description":"2002-2003 Fall &amp; more (View Only)"}]`)
		default:
			fmt.Fprint(w, `[]`)
		}
	}))
	defer server.Close()

	semesters, err := getSemesters(server.Client(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(pages, []string{"1", "2", "3", "4"}) {
		t.Fatalf("requested pages = %v", pages)
	}
	var ids []int
	for _, semester := range semesters {
		ids = append(ids, semester.ID)
	}
	if !reflect.DeepEqual(ids, []int{202612, 202602, 202504, 200504, 200201}) {
		t.Fatalf("semester IDs = %v", ids)
	}
	if !semesters[0].Medicine || semesters[0].Latest || !semesters[1].Latest {
		t.Fatalf("incorrect medicine/latest flags: %+v", semesters[:2])
	}
	for _, semester := range semesters[2:] {
		if !semester.ViewOnly || semester.Latest {
			t.Errorf("incorrect archived flags: %+v", semester)
		}
	}
	if !semesters[2].MI || !semesters[3].MI {
		t.Error("both modern and historical Marine Institute terms must be flagged")
	}
	if semesters[4].Name != "2002-2003 Fall & more" {
		t.Errorf("name = %q", semesters[4].Name)
	}
}

func TestGetSemestersRejectsIncompleteDiscovery(t *testing.T) {
	for _, test := range []struct {
		name   string
		status int
		body   string
	}{
		{"upstream failure", http.StatusServiceUnavailable, "unavailable"},
		{"invalid JSON", http.StatusOK, "<html>maintenance</html>"},
		{"invalid code", http.StatusOK, `[{"code":"invalid","description":"Fall"}]`},
		{"nonpositive code", http.StatusOK, `[{"code":"0","description":"Fall"}]`},
		{"repeated page", http.StatusOK, `[{"code":"202602","description":"Winter"}]`},
	} {
		t.Run(test.name, func(t *testing.T) {
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				if requests == 1 {
					fmt.Fprint(w, `[{"code":"202602","description":"Winter"}]`)
					return
				}
				w.WriteHeader(test.status)
				fmt.Fprint(w, test.body)
			}))
			defer server.Close()

			semesters, err := getSemesters(server.Client(), server.URL)
			if err == nil || semesters != nil {
				t.Fatalf("got semesters=%v, err=%v; want an error without a partial list", semesters, err)
			}
			if requests != 2 {
				t.Errorf("requests = %d, want 2", requests)
			}
		})
	}
}
