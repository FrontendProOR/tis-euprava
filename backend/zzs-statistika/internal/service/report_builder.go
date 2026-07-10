package service

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"tis-euprava/zzs-statistika/internal/domain"
)

// The report content is a structured JSON document so the MUP officer UI can render
// KPI tiles, pie/bar charts and a narrative — not just a plain text blob.

type reportSlice struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
}

type reportStat struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type reportSection struct {
	Title string        `json:"title"`
	Chart string        `json:"chart"` // "pie" | "bar"
	Data  []reportSlice `json:"data"`
}

type reportDocument struct {
	Title       string          `json:"title"`
	Type        string          `json:"type"`
	GeneratedAt string          `json:"generatedAt"`
	SourceID    string          `json:"sourceId"`
	Summary     []reportStat    `json:"summary"`
	Sections    []reportSection `json:"sections"`
	Narrative   string          `json:"narrative"`
}

const maxReportSlices = 7

// groupSlices sorts a count map descending and folds the long tail into "Ostalo"
// so pie charts stay readable (a categorical palette has a fixed slot count).
func groupSlices(counts map[string]float64) []reportSlice {
	slices := make([]reportSlice, 0, len(counts))
	for k, v := range counts {
		label := strings.TrimSpace(k)
		if label == "" {
			label = "Nepoznato"
		}
		slices = append(slices, reportSlice{Label: label, Value: v})
	}
	sort.Slice(slices, func(i, j int) bool {
		if slices[i].Value != slices[j].Value {
			return slices[i].Value > slices[j].Value
		}
		return slices[i].Label < slices[j].Label
	})
	if len(slices) > maxReportSlices {
		other := 0.0
		for _, s := range slices[maxReportSlices:] {
			other += s.Value
		}
		slices = slices[:maxReportSlices]
		if other > 0 {
			slices = append(slices, reportSlice{Label: "Ostalo", Value: other})
		}
	}
	return slices
}

func topLabel(slices []reportSlice) string {
	if len(slices) == 0 {
		return "—"
	}
	return slices[0].Label
}

// buildReportContent produces a rich JSON report document from real aggregated data.
func (s *AnalyticsService) buildReportContent(reportType domain.ReportType, sourceID string) string {
	doc := reportDocument{
		Type:        string(reportType),
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		SourceID:    sourceID,
		Summary:     []reportStat{},
		Sections:    []reportSection{},
	}

	switch reportType {
	case domain.ReportTrafficSafety:
		doc.Title = "Izveštaj o bezbednosti u saobraćaju"
		records, _ := s.violationRepo.ListViolations()
		byType := map[string]float64{}
		byRegion := map[string]float64{}
		total := 0.0
		for _, r := range records {
			byType[r.ViolationType] += float64(r.Count)
			byRegion[r.Region] += float64(r.Count)
			total += float64(r.Count)
		}
		typeSlices := groupSlices(byType)
		regionSlices := groupSlices(byRegion)
		doc.Summary = []reportStat{
			{"Ukupno prekršaja", fmt.Sprintf("%.0f", total)},
			{"Broj tipova prekršaja", fmt.Sprintf("%d", len(byType))},
			{"Broj regiona", fmt.Sprintf("%d", len(byRegion))},
			{"Najčešći tip", topLabel(typeSlices)},
		}
		doc.Sections = []reportSection{
			{"Prekršaji po tipu", "pie", typeSlices},
			{"Prekršaji po regionu", "bar", regionSlices},
		}
		doc.Narrative = fmt.Sprintf("U posmatranom periodu evidentirano je ukupno %.0f prekršaja u %d regiona. Najčešći tip prekršaja je \"%s\".", total, len(byRegion), topLabel(typeSlices))

	case domain.ReportCrimeStatistics:
		doc.Title = "Izveštaj o kriminalitetu"
		records, _ := s.violationRepo.ListCrimeRecords()
		byType := map[string]float64{}
		byRegion := map[string]float64{}
		total := 0.0
		for _, r := range records {
			byType[r.CrimeType] += float64(r.Count)
			byRegion[r.Region] += float64(r.Count)
			total += float64(r.Count)
		}
		typeSlices := groupSlices(byType)
		regionSlices := groupSlices(byRegion)
		doc.Summary = []reportStat{
			{"Ukupno krivičnih dela", fmt.Sprintf("%.0f", total)},
			{"Broj tipova", fmt.Sprintf("%d", len(byType))},
			{"Broj regiona", fmt.Sprintf("%d", len(byRegion))},
			{"Najčešće delo", topLabel(typeSlices)},
		}
		doc.Sections = []reportSection{
			{"Krivična dela po tipu", "pie", typeSlices},
			{"Krivična dela po regionu", "bar", regionSlices},
		}
		doc.Narrative = fmt.Sprintf("Evidentirano je ukupno %.0f krivičnih dela u %d regiona. Najzastupljenije delo je \"%s\".", total, len(byRegion), topLabel(typeSlices))

	case domain.ReportResidenceStatistics:
		doc.Title = "Izveštaj o prebivalištu"
		records, _ := s.violationRepo.ListResidenceStatistics()
		byRegion := map[string]float64{}
		total := 0.0
		for _, r := range records {
			byRegion[r.Region] += float64(r.Population)
			total += float64(r.Population)
		}
		regionSlices := groupSlices(byRegion)
		doc.Summary = []reportStat{
			{"Ukupno stanovnika (uzorak)", fmt.Sprintf("%.0f", total)},
			{"Broj regiona", fmt.Sprintf("%d", len(byRegion))},
			{"Najveći region", topLabel(regionSlices)},
		}
		doc.Sections = []reportSection{
			{"Stanovništvo po regionu", "pie", regionSlices},
		}
		doc.Narrative = fmt.Sprintf("Ukupna populacija u uzorku je %.0f, raspoređena u %d regiona.", total, len(byRegion))

	case domain.ReportSurveyAnalysis:
		doc.Title = "Analiza ankete"
		if survey, err := s.surveyRepo.FindSurveyByID(sourceID); err == nil {
			doc.Title = "Analiza ankete: " + survey.Title
		}
		responses, _ := s.surveyRepo.ListResponsesBySurveyID(sourceID)
		questions, _ := s.surveyRepo.ListQuestionsBySurveyID(sourceID)
		doc.Summary = []reportStat{
			{"Broj odgovora", fmt.Sprintf("%d", len(responses))},
			{"Broj pitanja", fmt.Sprintf("%d", len(questions))},
		}
		for _, q := range questions {
			counts := map[string]float64{}
			for _, resp := range responses {
				answers, _ := s.surveyRepo.ListAnswersByResponseID(resp.ID)
				for _, a := range answers {
					if a.QuestionID == q.ID {
						counts[a.Value]++
					}
				}
			}
			if len(counts) > 0 {
				doc.Sections = append(doc.Sections, reportSection{Title: q.Text, Chart: "pie", Data: groupSlices(counts)})
			}
		}
		doc.Narrative = fmt.Sprintf("Anketa je prikupila %d odgovora na %d pitanja.", len(responses), len(questions))

	default:
		doc.Title = "Analitički izveštaj"
		doc.Narrative = "Opšti analitički izveštaj."
	}

	payload, err := json.Marshal(doc)
	if err != nil {
		return `{"title":"Izveštaj","narrative":"Greška pri generisanju sadržaja."}`
	}
	return string(payload)
}
