package hook

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Report is what a worker hands back at the end of its step, as JSON in a
// ```report block. /task copies it into the pull request.
type Report struct {
	Worker    string      `json:"worker"`
	Issue     int         `json:"issue"`
	Did       []string    `json:"did"`
	Decisions *[]Decision `json:"decisions"`
	Evidence  []Evidence  `json:"evidence"`
	LeftAlone []string    `json:"leftAlone"`
	Blocked   string      `json:"blocked"` // a question for the owner; the step is not finished
}

// Decision is one choice the issue did not settle.
type Decision struct {
	Choice       string   `json:"choice"`
	Why          string   `json:"why"`
	Alternatives []string `json:"alternatives"`
	AskedOwner   bool     `json:"askedOwner"`
}

// Evidence ties an acceptance line to what covers it.
type Evidence struct {
	Acceptance string `json:"acceptance"`
	Test       string `json:"test"`
}

const reportHow = "End with a ```report block, as described in your instructions under Report."

// CheckReport says what is missing from a worker's final message, or "" when
// its report is complete.
func CheckReport(worker, message string) string {
	_, rest, found := strings.Cut(message, "```report")
	if !found {
		return "Your report is missing. " + reportHow
	}
	body, _, closed := strings.Cut(rest, "\n```")
	if !closed {
		return "Your report block is not closed. " + reportHow
	}
	var r Report
	if err := json.Unmarshal([]byte(body), &r); err != nil {
		return fmt.Sprintf("Your report is not valid JSON: %v. %s", err, reportHow)
	}
	var missing []string
	if r.Worker != worker {
		missing = append(missing, fmt.Sprintf("worker must be %q", worker))
	}
	if r.Issue <= 0 {
		missing = append(missing, "issue must be the issue number")
	}
	asking := strings.TrimSpace(r.Blocked) != ""
	if len(r.Did) == 0 && !asking {
		missing = append(missing, "did must list what you changed")
	}
	if r.Decisions == nil {
		missing = append(missing, "decisions is missing; use [] when the issue settled everything")
	} else {
		for i, d := range *r.Decisions {
			if strings.TrimSpace(d.Choice) == "" || strings.TrimSpace(d.Why) == "" || len(d.Alternatives) == 0 {
				missing = append(missing, fmt.Sprintf("decision %d needs a choice, a why and at least one alternative", i+1))
			}
		}
	}
	if len(r.Evidence) == 0 && !asking {
		missing = append(missing, "evidence must name the test for each acceptance line you covered")
	}
	for i, e := range r.Evidence {
		if strings.TrimSpace(e.Acceptance) == "" || strings.TrimSpace(e.Test) == "" {
			missing = append(missing, fmt.Sprintf("evidence %d needs an acceptance line and a test", i+1))
		}
	}
	if len(missing) == 0 {
		return ""
	}
	return "Your report is not complete: " + strings.Join(missing, "; ") + "."
}
