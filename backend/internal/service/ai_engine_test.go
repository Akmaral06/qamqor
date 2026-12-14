package service

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/qamqor/backend/internal/models"
)

func TestClassifyProblem_LaborKeywords(t *testing.T) {
	m := NewMockAIEngine()

	code, confidence := m.ClassifyProblem("Меня уволили без приказа, работодатель не платит зарплату уже два месяца")
	if code != "labor" {
		t.Fatalf("expected category %q, got %q", "labor", code)
	}
	if confidence <= 0 {
		t.Fatalf("expected positive confidence for a clear match, got %v", confidence)
	}
}

func TestClassifyProblem_FamilyKeywords(t *testing.T) {
	m := NewMockAIEngine()

	code, _ := m.ClassifyProblem("Хочу подать на развод и разделить имущество, есть несовершеннолетний ребенок")
	if code != "family" {
		t.Fatalf("expected category %q, got %q", "family", code)
	}
}

func TestClassifyProblem_NoKeywordsFallsBackToOther(t *testing.T) {
	m := NewMockAIEngine()

	code, confidence := m.ClassifyProblem("это случайный текст без явных юридических терминов вообще")
	if code != "other" {
		t.Fatalf("expected fallback category %q, got %q", "other", code)
	}
	if confidence != 0 {
		t.Fatalf("expected zero confidence when no keyword matched, got %v", confidence)
	}
}

func TestClassifyProblem_EmptyInput(t *testing.T) {
	m := NewMockAIEngine()

	code, confidence := m.ClassifyProblem("")
	if code != "other" || confidence != 0 {
		t.Fatalf("expected (other, 0) for empty input, got (%q, %v)", code, confidence)
	}
}

func TestClassifyProblem_TieBreakIsDeterministic(t *testing.T) {
	m := NewMockAIEngine()

	text := "развод и трудовой договор одновременно зарплат"
	first, _ := m.ClassifyProblem(text)
	for i := 0; i < 5; i++ {
		code, _ := m.ClassifyProblem(text)
		if code != first {
			t.Fatalf("classification is not deterministic: got %q then %q", first, code)
		}
	}
}

func TestNextQuestion_WalksScriptThenCompletes(t *testing.T) {
	m := NewMockAIEngine()

	// Neutral text that doesn't match any script question's keywords, so
	// every question in the script is still relevant and gets asked.
	ctx := IntakeContext{KnownText: "Проблема с работодателем, нужна помощь."}

	q0, done0 := m.NextQuestion("labor", ctx)
	if done0 || q0 == "" {
		t.Fatalf("expected a non-empty first question, got (%q, %v)", q0, done0)
	}
	ctx.Asked = append(ctx.Asked, q0)

	script := intakeScripts["labor"]
	for i := 1; i < len(script); i++ {
		q, done := m.NextQuestion("labor", ctx)
		if done || q == "" {
			t.Fatalf("expected question %d to still be returned, got (%q, %v)", i, q, done)
		}
		ctx.Asked = append(ctx.Asked, q)
	}

	_, doneAfter := m.NextQuestion("labor", ctx)
	if !doneAfter {
		t.Fatalf("expected done=true once every scripted question has been asked")
	}
}

func TestNextQuestion_UnknownCategoryFallsBackToOther(t *testing.T) {
	m := NewMockAIEngine()

	q, done := m.NextQuestion("not-a-real-category", IntakeContext{KnownText: "что-то произошло"})
	if done {
		t.Fatalf("did not expect done=true on the first question")
	}
	if q != intakeScripts["other"][0].Question {
		t.Fatalf("expected fallback to the 'other' script, got %q", q)
	}
}

func TestNextQuestion_SkipsAlreadyCoveredTopics(t *testing.T) {
	m := NewMockAIEngine()

	// The client's own description already answers questions 1 and 2 of the
	// labor script (written contract + a date of dismissal), so the engine
	// should skip straight to question 3.
	ctx := IntakeContext{
		KnownText: "У меня был трудовой договор. Меня уволили 15.03.2026.",
	}

	q, done := m.NextQuestion("labor", ctx)
	if done {
		t.Fatalf("did not expect done=true")
	}
	if q != intakeScripts["labor"][2].Question {
		t.Fatalf("expected the 3rd scripted question (already-covered ones skipped), got %q", q)
	}
}

func TestExpectedDocuments_KnownAndUnknownCategory(t *testing.T) {
	m := NewMockAIEngine()

	docs := m.ExpectedDocuments("labor")
	if len(docs) == 0 {
		t.Fatalf("expected at least one expected document for 'labor'")
	}

	fallback := m.ExpectedDocuments("does-not-exist")
	if len(fallback) != len(expectedDocsByCategory["other"]) {
		t.Fatalf("expected fallback to the 'other' document list for an unknown category")
	}
}

func TestExtractEvents_DMYFormat(t *testing.T) {
	m := NewMockAIEngine()

	events := m.ExtractEvents("Меня уволили 15.03.2024. Это было неожиданно.")
	if len(events) != 1 {
		t.Fatalf("expected exactly 1 extracted event, got %d: %+v", len(events), events)
	}
	want := time.Date(2024, time.March, 15, 0, 0, 0, 0, time.UTC)
	if !events[0].Date.Equal(want) {
		t.Fatalf("expected date %v, got %v", want, events[0].Date)
	}
}

func TestExtractEvents_ISOFormat(t *testing.T) {
	m := NewMockAIEngine()

	events := m.ExtractEvents("Договор был подписан 2023-11-02 в офисе компании.")
	if len(events) != 1 {
		t.Fatalf("expected exactly 1 extracted event, got %d", len(events))
	}
	want := time.Date(2023, time.November, 2, 0, 0, 0, 0, time.UTC)
	if !events[0].Date.Equal(want) {
		t.Fatalf("expected date %v, got %v", want, events[0].Date)
	}
}

func TestExtractEvents_MonthYearFormat(t *testing.T) {
	m := NewMockAIEngine()

	events := m.ExtractEvents("Проблема началась в сентябре 2022 года и до сих пор не решена.")
	if len(events) != 1 {
		t.Fatalf("expected exactly 1 extracted event, got %d", len(events))
	}
	want := time.Date(2022, time.September, 1, 0, 0, 0, 0, time.UTC)
	if !events[0].Date.Equal(want) {
		t.Fatalf("expected date %v, got %v", want, events[0].Date)
	}
}

func TestExtractEvents_SortedChronologically(t *testing.T) {
	m := NewMockAIEngine()

	text := "Договор подписан 2023-05-01. Первое нарушение произошло 10.01.2023. " +
		"Повторное нарушение зафиксировано в декабре 2023 года."
	events := m.ExtractEvents(text)
	if len(events) != 3 {
		t.Fatalf("expected 3 extracted events, got %d: %+v", len(events), events)
	}
	for i := 1; i < len(events); i++ {
		if events[i].Date.Before(events[i-1].Date) {
			t.Fatalf("events are not sorted chronologically: %v before %v", events[i].Date, events[i-1].Date)
		}
	}
}

func TestExtractEvents_InvalidCalendarDateIsIgnored(t *testing.T) {
	m := NewMockAIEngine()

	events := m.ExtractEvents("Это случилось 31.02.2024 согласно заявлению.")
	if len(events) != 0 {
		t.Fatalf("expected an impossible calendar date to be rejected, got %+v", events)
	}
}

func TestExtractEvents_NoDatesFound(t *testing.T) {
	m := NewMockAIEngine()

	events := m.ExtractEvents("В тексте нет ни одной даты вообще.")
	if len(events) != 0 {
		t.Fatalf("expected no extracted events, got %+v", events)
	}
}

func TestAnalyzeDocument_MatchesExpectedDocumentByFileName(t *testing.T) {
	m := NewMockAIEngine()

	cases := []struct {
		fileName string
		want     string
	}{
		{"trudovoy_dogovor.pdf", "Трудовой договор"},
		{"Приказ_об_увольнении.pdf", "Приказ об увольнении / уведомление"},
		{"chek.jpg", "Чек или подтверждение покупки"},
		{"random_scan_01.png", ""},
	}

	for _, tc := range cases {
		analysis := m.AnalyzeDocument(tc.fileName, "application/octet-stream", 2048)
		if analysis.SatisfiesDocument != tc.want {
			t.Errorf("file %q: expected SatisfiesDocument %q, got %q", tc.fileName, tc.want, analysis.SatisfiesDocument)
		}
		if analysis.Notes == "" {
			t.Errorf("file %q: expected a non-empty analysis note", tc.fileName)
		}
	}
}

func TestSummarize_IncludesCoreSections(t *testing.T) {
	m := NewMockAIEngine()

	now := time.Now()
	in := SummaryInput{
		Case: models.Case{
			ID:          uuid.New(),
			Description: "Клиента уволили без предупреждения и не выплатили расчёт.",
		},
		CategoryName: "Трудовые споры",
		IntakeAnswers: []models.AIIntakeMessage{
			{Role: models.IntakeRoleAI, Body: "Был ли заключён трудовой договор?"},
			{Role: models.IntakeRoleClient, Body: "Да, договор был подписан в офисе."},
		},
		Events: []models.CaseEvent{
			{EventDate: now.AddDate(0, 0, -30), Title: "Начало спора"},
			{EventDate: now, Title: "Увольнение"},
		},
		DocCount:    2,
		MissingDocs: []string{"Приказ об увольнении / уведомление"},
	}

	summary := m.Summarize(in)

	for _, want := range []string{
		"Трудовые споры",
		"Описание проблемы",
		"Да, договор был подписан в офисе.",
		"Хронология: восстановлено 2 событие(й)",
		"Документы: загружено 2.",
		"Приказ об увольнении / уведомление",
	} {
		if !strings.Contains(summary, want) {
			t.Errorf("expected summary to contain %q, got:\n%s", want, summary)
		}
	}

	if strings.Contains(summary, "Был ли заключён трудовой договор?") {
		t.Errorf("summary should only quote client answers, not the AI's own questions")
	}
}

func TestSummarize_NoEventsMentionsMissingChronology(t *testing.T) {
	m := NewMockAIEngine()

	summary := m.Summarize(SummaryInput{
		Case:         models.Case{Description: "Короткое описание."},
		CategoryName: "Прочее",
	})

	if !strings.Contains(summary, "даты в тексте не обнаружены") {
		t.Errorf("expected summary to flag the absence of extracted dates, got:\n%s", summary)
	}
}

func TestSummarize_LongDescriptionIsTruncated(t *testing.T) {
	m := NewMockAIEngine()

	long := strings.Repeat("а", 500)
	summary := m.Summarize(SummaryInput{
		Case:         models.Case{Description: long},
		CategoryName: "Прочее",
	})

	if strings.Contains(summary, strings.Repeat("а", 500)) {
		t.Errorf("expected a 500-character description to be truncated in the summary")
	}
	if !strings.Contains(summary, "…") {
		t.Errorf("expected an ellipsis marker after truncation")
	}
}

func TestClamp(t *testing.T) {
	cases := []struct{ v, lo, hi, want float64 }{
		{-1, 0, 1, 0},
		{2, 0, 1, 1},
		{0.5, 0, 1, 0.5},
	}
	for _, tc := range cases {
		if got := clamp(tc.v, tc.lo, tc.hi); got != tc.want {
			t.Errorf("clamp(%v, %v, %v) = %v, want %v", tc.v, tc.lo, tc.hi, got, tc.want)
		}
	}
}

func TestSafeDate_RejectsImpossibleDates(t *testing.T) {
	if _, ok := safeDate(2024, time.February, 30); ok {
		t.Errorf("expected Feb 30 to be rejected")
	}
	if _, ok := safeDate(1800, time.January, 1); ok {
		t.Errorf("expected a year before 1900 to be rejected")
	}
	if _, ok := safeDate(2024, time.January, 15); !ok {
		t.Errorf("expected a valid date to be accepted")
	}
}

func TestSplitSentences(t *testing.T) {
	got := splitSentences("Первое предложение. Второе предложение! Третье?\nЧетвёртое")
	want := []string{"Первое предложение", "Второе предложение", "Третье", "Четвёртое"}
	if len(got) != len(want) {
		t.Fatalf("expected %d sentences, got %d: %+v", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("sentence %d: expected %q, got %q", i, want[i], got[i])
		}
	}
}

func TestTrimForTitle_LongStringIsTruncated(t *testing.T) {
	long := strings.Repeat("ё", 100)
	got := trimForTitle(long)
	runes := []rune(got)
	if len(runes) != 81 {
		t.Fatalf("expected trimmed title of 81 runes, got %d", len(runes))
	}
}
