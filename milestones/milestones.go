package milestones

import (
	"fmt"

	parkrun "github.com/chooklii/parkrun-milestones-ui/internal/parkrun"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
)

const (
	hofgartenEventID      = "hofgarten"
	hofgartenForceReload  = false
	hofgartenMinActive    = 0.3
	hofgartenMaxRuns      = uint64(10)
	hofgartenRenderAsHTML = true
)

func formatMilestone(number int64) string {
	s := fmt.Sprintf("%d", number)
	if parkrun.Milestone(number + 1) {
		return "*" + s
	}
	return s
}

// GenerateHofgartenReport fetches milestone candidates for the hardcoded "hofgarten"
// parkrun event using the package constants and returns the formatted report.
func GenerateHofgartenReport() (string, error) {
	if hofgartenForceReload {
		parkrun.MaxFileAge = 0
	}

	event, err := parkrun.LookupEvent(hofgartenEventID)
	if err != nil {
		return "", fmt.Errorf("looking up event %q: %w", hofgartenEventID, err)
	}

	parkrunners, examinedRuns, err := event.GetActiveParkrunners(hofgartenMinActive, hofgartenMaxRuns)
	if err != nil {
		return "", fmt.Errorf("fetching active parkrunners for %q: %w", event.Name, err)
	}

	junior := event.IsJuniorParkrun()

	t := table.NewWriter()
	t.SetStyle(table.StyleLight)
	t.SetTitle(fmt.Sprintf("Kommende Meilensteine beim \n%s\n #%d", event.Name, len(event.Runs)+1))
	t.AppendHeader(table.Row{"Name", "Läufe", "Helferpunkte", "Teilnahmen (der letzten 10 Läufe)"})

	for _, parkrunner := range parkrunners {
		runsCount := parkrunner.Runs
		if junior {
			runsCount = parkrunner.JuniorRuns
		}

		if parkrun.Milestone(runsCount+1) || parkrun.Milestone(parkrunner.Vols+1) {
			t.AppendRow(table.Row{
				parkrunner.Name,
				formatMilestone(runsCount),
				formatMilestone(parkrunner.Vols),
				fmt.Sprintf("%d/%d", len(parkrunner.Active), examinedRuns),
			})
		}
	}

	t.SetColumnConfigs([]table.ColumnConfig{
		{Number: 1, WidthMin: 30, AlignHeader: text.AlignLeft},
		{Number: 2, WidthMin: 4, Align: text.AlignRight, AlignHeader: text.AlignLeft},
		{Number: 3, WidthMin: 4, Align: text.AlignRight, AlignHeader: text.AlignLeft},
		{Number: 4, WidthMin: 5, Align: text.AlignRight, AlignHeader: text.AlignLeft},
	})

	if hofgartenRenderAsHTML {
		return t.RenderHTML(), nil
	}
	return t.Render(), nil
}
