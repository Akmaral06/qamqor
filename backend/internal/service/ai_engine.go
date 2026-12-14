package service

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/qamqor/backend/internal/models"
)

type AIEngine interface {
	ClassifyProblem(description string) (code string, confidence float64)

	// NextQuestion looks at everything the client has already said
	// (ctx.KnownText) and which questions were already sent (ctx.Asked), and
	// picks the next *relevant* question from the category's script - a
	// question is skipped if its topic is already covered by the client's
	// own words, so the dialogue doesn't repeat itself.
	NextQuestion(categoryCode string, ctx IntakeContext) (question string, done bool)

	// Advice produces a short, situation-specific recommendation once the
	// intake dialogue is finished, based on the category and what is (and
	// isn't) known yet.
	Advice(categoryCode string, ctx IntakeContext) string

	// AnswerFollowUp answers a free-form question the client asks after the
	// structured intake dialogue (and its advice) is already finished - it
	// lets the client keep asking the AI things instead of being locked out
	// of the chat once NextQuestion first returns done=true.
	AnswerFollowUp(categoryCode string, ctx IntakeContext, question string) string

	ExtractEvents(text string) []EventDraft

	ExpectedDocuments(categoryCode string) []string

	AnalyzeDocument(fileName, mimeType string, sizeBytes int64) DocumentAnalysis

	Summarize(input SummaryInput) string
}

// IntakeContext carries everything the engine knows about this intake so far,
// so questions and advice can depend on the actual situation instead of a
// fixed script position.
type IntakeContext struct {
	KnownText string   // original description + every client answer, concatenated
	Asked     []string // exact text of AI questions already sent in this case
}

func (c IntakeContext) alreadyAsked(question string) bool {
	for _, a := range c.Asked {
		if a == question {
			return true
		}
	}
	return false
}

func (c IntakeContext) covers(keywords []string) bool {
	text := strings.ToLower(c.KnownText)
	for _, kw := range keywords {
		if strings.Contains(text, kw) {
			return true
		}
	}
	return false
}

// hasDate reports whether the known text already contains a recognizable
// date (same patterns used by ExtractEvents), so date-asking questions can
// be skipped once a date is already on record.
func (c IntakeContext) hasDate() bool {
	return reDMY.MatchString(c.KnownText) || reISO.MatchString(c.KnownText) || reMonthYear.MatchString(c.KnownText)
}

type EventDraft struct {
	Date        time.Time
	Title       string
	Description string
}

type DocumentAnalysis struct {
	Notes             string
	SatisfiesDocument string
}

type SummaryInput struct {
	Case          models.Case
	CategoryName  string
	IntakeAnswers []models.AIIntakeMessage
	Events        []models.CaseEvent
	DocCount      int
	MissingDocs   []string
}

type MockAIEngine struct{}

func NewMockAIEngine() *MockAIEngine { return &MockAIEngine{} }

var categoryKeywords = map[string][]string{
	"labor": {
		"зарплат", "уволил", "уволен", "увольнен", "трудов", "работодател",
		"отпуск", "сверхурочн", "трудовой договор", "сокращен",
	},
	"family": {
		"развод", "алимент", "супруг", "раздел имущества", "опек", "брак", "ребенк", "ребёнк",
	},
	"housing": {
		"аренда", "квартир", "сосед", "жкх", "коммунальн", "выселе", "дом", "ипотек",
	},
	"consumer": {
		"магазин", "продавец", "гарантия", "возврат товара", "некачествен", "потребител", "чек",
	},
	"contract": {
		"договор", "контрагент", "поставк", "обязательств", "неустойк", "подряд",
	},
	"inheritance": {
		"наследств", "завещан", "наследник", "нотариус",
	},
	"admin": {
		"госорган", "штраф", "акимат", "госуслуг", "чиновник", "лицензи",
	},
	"criminal": {
		"уголовн", "полици", "арест", "обвинени", "следстви", "кража", "мошенничеств",
	},
}

var categoryOrder = []string{
	"labor", "family", "housing", "consumer", "contract", "inheritance", "admin", "criminal",
}

func (m *MockAIEngine) ClassifyProblem(description string) (string, float64) {
	text := strings.ToLower(description)
	bestCode := "other"
	bestScore := 0
	totalWords := wordCount(text)

	for _, code := range categoryOrder {
		score := 0
		for _, kw := range categoryKeywords[code] {
			score += strings.Count(text, kw)
		}
		if score > bestScore {
			bestScore = score
			bestCode = code
		}
	}

	confidence := 0.0
	if totalWords > 0 {
		confidence = clamp(float64(bestScore)/float64(min(totalWords, 20)), 0, 1)
	}
	if bestScore == 0 {
		return "other", 0
	}
	return bestCode, confidence
}

// intakeQuestion pairs a script question with the keywords that mean the
// client already covered that topic in their own words - if any keyword is
// present in the known text, the question is skipped instead of repeated.
type intakeQuestion struct {
	Question string
	Keywords []string
	// NeedsDate marks a "when did this happen" style question - it's
	// skipped once the client's own words already contain a recognizable
	// date, instead of relying on generic keywords like "month"/"year".
	NeedsDate bool
}

var intakeScripts = map[string][]intakeQuestion{
	"labor": {
		{Question: "Был ли заключён трудовой договор в письменной форме?", Keywords: []string{"трудовой договор", "договор был", "без договора", "не было договора"}},
		{Question: "Когда произошло увольнение или с какого момента не выплачивается зарплата?", Keywords: []string{"уволил", "уволен", "не плат", "не выплач"}, NeedsDate: true},
		{Question: "Получали ли вы официальное уведомление или приказ об увольнении?", Keywords: []string{"приказ", "уведомлен"}},
		{Question: "Есть ли у вас расчётные листки или переписка, подтверждающая долг по зарплате?", Keywords: []string{"расчетн", "расчётн", "переписк", "выписк"}},
	},
	"family": {
		{Question: "Брак официально зарегистрирован или речь о гражданском браке?", Keywords: []string{"зарегистрирован", "гражданск", "загс", "брак оформлен"}},
		{Question: "Есть ли несовершеннолетние дети, затронутые этой ситуацией?", Keywords: []string{"ребен", "ребён", "дет", "несовершеннолетн"}},
		{Question: "Уже подавалось заявление в суд или в ЗАГС по этому вопросу?", Keywords: []string{"подал", "заявлен", "суд"}},
		{Question: "Есть ли спор об имуществе, которое нужно разделить?", Keywords: []string{"имуществ", "раздел"}},
	},
	"housing": {
		{Question: "Это спор с арендодателем, соседями или управляющей компанией?", Keywords: []string{"арендодател", "сосед", "ук ", "управляющ"}},
		{Question: "Есть ли письменный договор аренды или иной документ?", Keywords: []string{"договор аренды", "без договора", "есть договор"}},
		{Question: "Когда возникла проблема впервые?", Keywords: []string{"начал"}, NeedsDate: true},
		{Question: "Обращались ли вы ранее с письменной претензией?", Keywords: []string{"претензи", "обращал"}},
	},
	"consumer": {
		{Question: "Какой товар или услугу вы приобрели и когда?", Keywords: []string{"купил", "приобрел", "приобрёл", "заказал"}},
		{Question: "Обращались ли вы с претензией к продавцу или исполнителю?", Keywords: []string{"претензи", "обращал", "жалоб"}},
		{Question: "Сохранился ли чек или иное подтверждение покупки?", Keywords: []string{"чек", "квитанц", "подтвержден"}},
	},
	"contract": {
		{Question: "Какой стороной договора вы являетесь и что должен был сделать контрагент?", Keywords: []string{"контрагент", "сторон", "обязан был"}},
		{Question: "Когда наступил срок исполнения обязательства?", Keywords: []string{"срок", "должен был"}},
		{Question: "Направляли ли вы контрагенту письменную претензию?", Keywords: []string{"претензи", "направля"}},
	},
	"inheritance": {
		{Question: "Открыто ли наследственное дело у нотариуса?", Keywords: []string{"нотариус", "наследственное дело"}},
		{Question: "Есть ли завещание или наследование происходит по закону?", Keywords: []string{"завещан", "по закону"}},
		{Question: "Кто ещё претендует на наследство, кроме вас?", Keywords: []string{"претенд", "наследник"}},
	},
	"admin": {
		{Question: "Какой государственный орган принял решение, с которым вы не согласны?", Keywords: []string{"акимат", "госорган", "орган вынес", "министерств", "управлен"}},
		{Question: "Когда было вынесено это решение и получали ли вы его в письменном виде?", Keywords: []string{"вынесен", "получил решение", "письменном виде"}},
		{Question: "Пытались ли вы обжаловать решение в досудебном порядке?", Keywords: []string{"обжалова", "досудебн"}},
	},
	"criminal": {
		{Question: "Вы являетесь потерпевшим или в отношении вас ведётся производство?", Keywords: []string{"потерпевш", "подозрева", "обвиня"}},
		{Question: "На какой стадии находится дело (заявление, следствие, суд)?", Keywords: []string{"следстви", "в суде", "заявлен подал"}},
		{Question: "Есть ли у вас номер материала/дела или контакт следователя?", Keywords: []string{"номер дела", "номер материала", "следовател"}},
	},
	"other": {
		{Question: "Опишите, пожалуйста, когда примерно началась эта ситуация.", Keywords: []string{"начал"}, NeedsDate: true},
		{Question: "С кем именно у вас возник спор или проблема (физлицо, компания, госорган)?", Keywords: []string{"компани", "фирм", "госорган", "сосед", "работодат"}},
		{Question: "Какого результата вы хотели бы добиться?", Keywords: []string{"хочу добиться", "хотел бы", "результат"}},
	},
}

func (m *MockAIEngine) NextQuestion(categoryCode string, ctx IntakeContext) (string, bool) {
	script, ok := intakeScripts[categoryCode]
	if !ok {
		script = intakeScripts["other"]
	}
	for _, q := range script {
		if ctx.alreadyAsked(q.Question) {
			continue
		}
		if ctx.covers(q.Keywords) {
			continue // the client already told us this in their own words
		}
		if q.NeedsDate && ctx.hasDate() {
			continue // a date is already on record
		}
		return q.Question, false
	}
	return "", true
}

var expectedDocsByCategory = map[string][]string{
	"labor":       {"Трудовой договор", "Приказ об увольнении / уведомление", "Расчётный лист или выписка о зарплате"},
	"family":      {"Свидетельство о браке", "Свидетельство о рождении ребёнка (если есть дети)"},
	"housing":     {"Договор аренды", "Переписка/претензия по спору"},
	"consumer":    {"Чек или подтверждение покупки", "Письменная претензия продавцу"},
	"contract":    {"Текст договора", "Переписка с контрагентом / претензия"},
	"inheritance": {"Завещание (если есть)", "Документы, подтверждающие родство"},
	"admin":       {"Копия решения госоргана", "Досудебная жалоба (если подавалась)"},
	"criminal":    {"Талон о регистрации заявления", "Постановление / документы следствия"},
	"other":       {"Любые документы, относящиеся к ситуации"},
}

func (m *MockAIEngine) ExpectedDocuments(categoryCode string) []string {
	if docs, ok := expectedDocsByCategory[categoryCode]; ok {
		return docs
	}
	return expectedDocsByCategory["other"]
}

// baseAdvice is a short, practical first recommendation per category -
// "what you should do in this situation", in plain language for someone who
// is not a lawyer.
var baseAdvice = map[string]string{
	"labor":       "Соберите все документы о трудовых отношениях (договор, приказы, расчётные листки, переписку) и направьте работодателю письменную претензию с требованием выплаты и сроком ответа — это понадобится, если дело дойдёт до суда или трудовой инспекции.",
	"family":      "Если вопрос касается имущества или детей, постарайтесь договориться письменно (соглашение, переписка) — это ускорит дело и снизит расходы; при недостижении согласия готовьте документы для подачи иска в суд по месту жительства.",
	"housing":     "Зафиксируйте нарушение (фото, акт, переписка) и направьте письменную претензию второй стороне с разумным сроком устранения — без неё суд может отказать в иске, ссылаясь на отсутствие досудебного урегулирования.",
	"consumer":    "По закону о защите прав потребителей у вас есть право на возврат, обмен или ремонт — направьте продавцу письменную претензию с копией чека и указанием срока ответа (обычно 10 дней) до обращения в суд.",
	"contract":    "Проверьте, нарушён ли срок или объём обязательства по договору, зафиксируйте нарушение документально и направьте контрагенту претензию с требованием исполнения или неустойки — это обязательный шаг перед иском.",
	"inheritance": "Обратитесь к нотариусу по месту открытия наследства как можно раньше — на принятие наследства отводится 6 месяцев; подготовьте документы, подтверждающие родство.",
	"admin":       "Обжалуйте решение сначала в досудебном порядке (вышестоящий орган), если это ещё не сделано — это часто обязательный шаг перед обращением в суд, и соблюдайте сроки обжалования, указанные в решении.",
	"criminal":    "Если вы потерпевший — убедитесь, что заявление зарегистрировано (получите талон с номером); если в отношении вас ведётся производство — как можно скорее привлеките защитника и не давайте показаний без консультации с юристом.",
	"other":       "Опишите ситуацию максимально подробно и соберите любые документы и переписку, относящиеся к делу — это поможет юристу быстрее оценить перспективы и предложить решение.",
}

func (m *MockAIEngine) Advice(categoryCode string, ctx IntakeContext) string {
	advice, ok := baseAdvice[categoryCode]
	if !ok {
		advice = baseAdvice["other"]
	}

	var extra []string
	lower := strings.ToLower(ctx.KnownText)
	hasAny := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(lower, w) {
				return true
			}
		}
		return false
	}

	switch categoryCode {
	case "labor", "housing", "contract", "consumer":
		if hasAny("без договора", "не было договора", "устно") {
			extra = append(extra, "Письменного договора нет — соберите косвенные доказательства (переписку, свидетелей, платёжные документы), так как без них доказать свою позицию будет сложнее.")
		}
		if !hasAny("претензи") {
			extra = append(extra, "Письменная претензия пока не направлялась — рекомендуем сделать это до обращения в суд, с указанием требований и разумного срока ответа.")
		}
	case "admin":
		if !hasAny("обжалова", "досудебн") {
			extra = append(extra, "Досудебное обжалование ещё не подавалось — обычно это обязательный шаг, без которого суд может вернуть иск.")
		}
	case "inheritance":
		if !hasAny("нотариус") {
			extra = append(extra, "Обращение к нотариусу пока не упомянуто — сделайте это в приоритете, учитывая 6-месячный срок на принятие наследства.")
		}
	}

	if len(extra) == 0 {
		return "Совет ИИ: " + advice
	}
	return "Совет ИИ: " + advice + " " + strings.Join(extra, " ")
}

// AnswerFollowUp is the rule-based fallback for free-form follow-up
// questions (used when no real LLM is configured, or the LLM call fails) -
// it can't reason about an arbitrary question, so it points the client to
// the category's baseline advice and to the case's assigned lawyer for
// anything more specific.
func (m *MockAIEngine) AnswerFollowUp(categoryCode string, ctx IntakeContext, question string) string {
	advice, ok := baseAdvice[categoryCode]
	if !ok {
		advice = baseAdvice["other"]
	}
	return "Для точного ответа на этот вопрос лучше всего уточнить у юриста, который ведёт дело, в чате «Сообщения» — он учитывает все детали дела. " +
		"Пока общая рекомендация по вашей ситуации: " + advice
}

var (
	reDMY       = regexp.MustCompile(`\b(\d{1,2})[./](\d{1,2})[./](\d{4})\b`)
	reISO       = regexp.MustCompile(`\b(\d{4})-(\d{2})-(\d{2})\b`)
	reMonthYear = regexp.MustCompile(`(?i)\b(январ[ья]|феврал[ья]|март[а]?|апрел[ья]|ма[йя]|июн[ья]|июл[ья]|август[а]?|сентябр[ья]|октябр[ья]|ноябр[ья]|декабр[ья])\s+(\d{4})`)

	monthIndex = map[string]time.Month{
		"январ": time.January, "феврал": time.February, "март": time.March,
		"апрел": time.April, "ма": time.May, "июн": time.June, "июл": time.July,
		"август": time.August, "сентябр": time.September, "октябр": time.October,
		"ноябр": time.November, "декабр": time.December,
	}
)

func (m *MockAIEngine) ExtractEvents(text string) []EventDraft {
	var drafts []EventDraft
	sentences := splitSentences(text)

	for _, s := range sentences {
		if loc := reDMY.FindStringSubmatchIndex(s); loc != nil {
			match := reDMY.FindStringSubmatch(s)
			d, _ := strconv.Atoi(match[1])
			mo, _ := strconv.Atoi(match[2])
			y, _ := strconv.Atoi(match[3])
			if t, ok := safeDate(y, time.Month(mo), d); ok {
				drafts = append(drafts, EventDraft{Date: t, Title: trimForTitle(s), Description: strings.TrimSpace(s)})
				continue
			}
		}
		if match := reISO.FindStringSubmatch(s); match != nil {
			y, _ := strconv.Atoi(match[1])
			mo, _ := strconv.Atoi(match[2])
			d, _ := strconv.Atoi(match[3])
			if t, ok := safeDate(y, time.Month(mo), d); ok {
				drafts = append(drafts, EventDraft{Date: t, Title: trimForTitle(s), Description: strings.TrimSpace(s)})
				continue
			}
		}
		if match := reMonthYear.FindStringSubmatch(s); match != nil {
			stem := strings.ToLower(match[1])
			year, _ := strconv.Atoi(match[2])
			for prefix, mo := range monthIndex {
				if strings.HasPrefix(stem, prefix) {
					if t, ok := safeDate(year, mo, 1); ok {
						drafts = append(drafts, EventDraft{Date: t, Title: trimForTitle(s), Description: strings.TrimSpace(s)})
					}
					break
				}
			}
		}
	}

	sort.Slice(drafts, func(i, j int) bool { return drafts[i].Date.Before(drafts[j].Date) })
	return drafts
}

func (m *MockAIEngine) AnalyzeDocument(fileName, mimeType string, sizeBytes int64) DocumentAnalysis {
	lower := strings.ToLower(fileName)
	note := fmt.Sprintf(
		"Эмуляция ИИ-анализа: файл %q (%s, %.1f КБ) принят и поставлен в очередь. "+
			"В тестовой версии реальный анализ содержимого не выполняется — "+
			"решение о достаточности документа остаётся за юристом.",
		fileName, mimeType, float64(sizeBytes)/1024,
	)

	satisfies := ""
	switch {
	case strings.Contains(lower, "договор"):
		satisfies = "Трудовой договор"
	case strings.Contains(lower, "приказ"), strings.Contains(lower, "увольнен"):
		satisfies = "Приказ об увольнении / уведомление"
	case strings.Contains(lower, "расчет"), strings.Contains(lower, "расчёт"), strings.Contains(lower, "зарплат"):
		satisfies = "Расчётный лист или выписка о зарплате"
	case strings.Contains(lower, "чек"):
		satisfies = "Чек или подтверждение покупки"
	case strings.Contains(lower, "претензи"):
		satisfies = "Письменная претензия продавцу"
	}

	return DocumentAnalysis{Notes: note, SatisfiesDocument: satisfies}
}

func (m *MockAIEngine) Summarize(in SummaryInput) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Категория: %s.\n", in.CategoryName)

	desc := strings.TrimSpace(in.Case.Description)
	if len(desc) > 400 {
		desc = desc[:400] + "…"
	}
	fmt.Fprintf(&b, "Описание проблемы от клиента: %s\n", desc)

	if len(in.IntakeAnswers) > 0 {
		b.WriteString("Уточнения по итогам диалога с ИИ:\n")
		for _, a := range in.IntakeAnswers {
			if a.Role == models.IntakeRoleClient {
				fmt.Fprintf(&b, "  • %s\n", strings.TrimSpace(a.Body))
			}
		}
	}

	if len(in.Events) > 0 {
		fmt.Fprintf(&b, "Хронология: восстановлено %d событие(й), от %s до %s.\n",
			len(in.Events), in.Events[0].EventDate.Format("02.01.2006"), in.Events[len(in.Events)-1].EventDate.Format("02.01.2006"))
	} else {
		b.WriteString("Хронология: даты в тексте не обнаружены — рекомендуется уточнить у клиента.\n")
	}

	fmt.Fprintf(&b, "Документы: загружено %d.\n", in.DocCount)
	if len(in.MissingDocs) > 0 {
		fmt.Fprintf(&b, "Вероятно отсутствуют: %s.\n", strings.Join(in.MissingDocs, ", "))
	}

	return b.String()
}

func wordCount(s string) int {
	return len(strings.Fields(s))
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func safeDate(y int, mo time.Month, d int) (time.Time, bool) {
	if y < 1900 || y > 2100 || mo < 1 || mo > 12 || d < 1 || d > 31 {
		return time.Time{}, false
	}
	t := time.Date(y, mo, d, 0, 0, 0, 0, time.UTC)
	return t, true
}

var (
	sentenceSplitRe  = regexp.MustCompile(`[.!?\n]+`)
	protectDateDotRe = regexp.MustCompile(`(\d)\.(\d)`)
)

// protectDateNumerals hides the dots inside a DMY date (e.g. "10.12.2026")
// from the sentence splitter below by swapping them for a placeholder byte
// that never appears in normal text. Without this, "Это случилось
// 10.12.2026." would be cut into "10", "12" and "2026" at each lone dot,
// and reDMY would never see the date as one piece - which is exactly why
// dates typed in the intake chat were silently dropped from the timeline.
// The substitution is re-run until it stops changing anything because a
// run like "1.2.2024" has overlapping digit-dot-digit windows that a single
// non-overlapping regexp pass can't fully cover in one go.
func protectDateNumerals(s string) string {
	for {
		next := protectDateDotRe.ReplaceAllString(s, "$1\x00$2")
		if next == s {
			return s
		}
		s = next
	}
}

func splitSentences(text string) []string {
	parts := sentenceSplitRe.Split(protectDateNumerals(text), -1)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.ReplaceAll(p, "\x00", ".")
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func trimForTitle(s string) string {
	s = strings.TrimSpace(s)
	runes := []rune(s)
	if len(runes) > 80 {
		return string(runes[:80]) + "…"
	}
	return s
}
