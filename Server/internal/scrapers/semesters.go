package scrapers

import (
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"

	"github.com/evaan/Claret/internal/util"
)

func GetSemesters() ([]util.Semester, error) {
	return getSemesters(upstreamClient, "https://self-service.mun.ca/StudentRegistrationSsb/ssb/classSearch/getTerms")
}

func getSemesters(client *http.Client, endpoint string) ([]util.Semester, error) {
	// Banner's offset is a one-based page number, not a row offset.
	// max=0 defaults to ten results; it does not mean unlimited.
	const pageSize = 100
	foundLatest := false
	var semesters []util.Semester
	seen := make(map[int]bool)

	for page := 1; ; page++ {
		resp, err := client.Get(endpoint + "?searchTerm=&offset=" + strconv.Itoa(page) + "&max=" + strconv.Itoa(pageSize))
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return nil, fmt.Errorf("received status code %d when requesting semesters page %d", resp.StatusCode, page)
		}
		body, err := util.ReadBody(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		var results []struct {
			Code        string `json:"code"`
			Description string `json:"description"`
		}
		if err := json.Unmarshal(body, &results); err != nil {
			return nil, err
		}
		if len(results) == 0 {
			return semesters, nil
		}
		before := len(semesters)
		for _, semester := range results {
			id, err := strconv.Atoi(semester.Code)
			if err != nil || id <= 0 {
				return nil, fmt.Errorf("invalid semester code %q on page %d", semester.Code, page)
			}
			if seen[id] {
				continue
			}
			seen[id] = true
			semesters = append(semesters, util.Semester{
				ID:       id,
				Name:     html.UnescapeString(strings.Replace(semester.Description, " (View Only)", "", 1)),
				Latest:   !foundLatest && !strings.Contains(semester.Description, "M"),
				Medicine: strings.Contains(semester.Description, "Medicine"),
				MI:       strings.Contains(semester.Description, "MI") || strings.Contains(semester.Description, "Marine Inst"),
				ViewOnly: strings.Contains(semester.Description, "(View Only)"),
			})
			if !foundLatest && !strings.Contains(semester.Description, "M") {
				foundLatest = true
			}
		}
		if len(semesters) == before {
			return nil, fmt.Errorf("semester pagination made no progress on page %d", page)
		}
	}
}
