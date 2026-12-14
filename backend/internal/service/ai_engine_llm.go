package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/qamqor/backend/internal/config"
	"github.com/qamqor/backend/internal/models"
)

// LLMAIEngine replaces the scripted intake dialogue (NextQuestion/Advice)
// with real calls to an OpenAI-compatible chat-completions API (Groq by
// default - free, no card required; any OpenAI-compatible provider works by
// changing AI_BASE_URL/AI_MODEL). Everything else (classification, event
// extraction, expected-document lists, document "analysis") still runs on
// the embedded MockAIEngine's rule-based logic - this project only asked for
// a real AI in the intake dialogue, not everywhere.
type LLMAIEngine struct {
	*MockAIEngine
	client  *http.Client
	apiKey  string
	baseURL string
	model   string
}

func NewLLMAIEngine(cfg config.AIConfig) *LLMAIEngine {
	return &LLMAIEngine{
		MockAIEngine: NewMockAIEngine(),
		client:       &http.Client{Timeout: 25 * time.Second},
		apiKey:       cfg.APIKey,
		baseURL:      strings.TrimRight(cfg.BaseURL, "/"),
		model:        cfg.Model,
	}
}

// NewAIEngine picks the real engine when an API key is configured, and
// quietly falls back to the mock engine otherwise, so the app keeps working
// even without an AI key set up.
func NewAIEngine(cfg config.AIConfig) AIEngine {
	if strings.TrimSpace(cfg.APIKey) == "" {
		log.Println("AI_API_KEY not set - using the built-in rule-based intake engine instead of a real LLM")
		return NewMockAIEngine()
	}
	return NewLLMAIEngine(cfg)
}

var categoryDisplayNames = map[string]string{
	"labor":       "трудовой спор",
	"family":      "семейное право",
	"housing":     "жилищный спор",
	"consumer":    "защита прав потребителей",
	"contract":    "договорный спор",
	"inheritance": "наследственное право",
	"admin":       "обжалование решения госоргана",
	"criminal":    "уголовное дело",
	"other":       "юридический вопрос общего характера",
}

func categoryDisplayName(code string) string {
	if name, ok := categoryDisplayNames[code]; ok {
		return name
	}
	return categoryDisplayNames["other"]
}

type intakeLLMResponse struct {
	Done    bool   `json:"done"`
	Message string `json:"message"`
}

const intakeSystemPrompt = `Ты - ИИ-ассистент юридической интейк-системы в Казахстане. Клиент описывает свою ситуацию, а ты уточняешь недостающие факты короткими вопросами, прежде чем дело передадут юристу.

Правила:
- Категория обращения дана тебе ниже - задавай вопросы строго по теме этой категории.
- Никогда не повторяй вопрос, который уже был задан (список уже заданных вопросов дан ниже), даже перефразированный другими словами, и не спрашивай то, что клиент уже сам сообщил.
- Задавай только ОДИН короткий вопрос за раз, на русском языке, без вступлений и объяснений.
- Если из уже известного не ясна точная дата или период события - в первую очередь уточни именно дату/период (например: "Когда именно это произошло?", "Какого числа вы обратились в суд?"), это нужно для хронологии дела.
- Как только у тебя достаточно фактов для передачи дела юристу (обычно 2-4 вопроса), заверши диалог - не задавай вопросы ради количества.
- Отвечай СТРОГО в формате JSON без markdown и без пояснений вокруг: {"done": true или false, "message": "..."}.
  Если done=false - message это следующий вопрос клиенту.
  Если done=true - message это пустая строка "".`

// NextQuestion asks the LLM, given everything known so far, either for the
// next relevant question or to say the dialogue is complete. If the LLM
// repeats (or closely rephrases) an already-asked question, it gets one
// retry with an explicit note about the repeat before falling back to the
// deterministic, repeat-proof script - a single bad draw shouldn't throw
// away the whole point of asking a real, situation-aware question.
func (e *LLMAIEngine) NextQuestion(categoryCode string, ctx IntakeContext) (string, bool) {
	msg, done, ok := e.requestIntakeQuestion(categoryCode, ctx, "")
	if !ok {
		return e.MockAIEngine.NextQuestion(categoryCode, ctx)
	}
	if done {
		return "", true
	}
	if !questionAlreadyAsked(msg, ctx.Asked) {
		return msg, false
	}

	log.Printf("ai engine: LLM repeated a previously asked question (%q), asking it to try again", msg)
	retryNote := fmt.Sprintf(
		"\n\nВНИМАНИЕ: вопрос %q уже был задан (или слишком похож на уже заданный) - составь другой, по-настоящему новый вопрос по другой теме, либо заверши диалог (done=true), если больше нечего уточнять.",
		msg,
	)
	msg2, done2, ok2 := e.requestIntakeQuestion(categoryCode, ctx, retryNote)
	if ok2 && done2 {
		return "", true
	}
	if ok2 && !questionAlreadyAsked(msg2, ctx.Asked) {
		return msg2, false
	}

	// Still a repeat (or the retry itself failed) - fall back to the
	// deterministic script instead of showing the client the same question
	// twice.
	log.Printf("ai engine: LLM repeated a previously asked question again after retry, falling back to rule-based engine")
	return e.MockAIEngine.NextQuestion(categoryCode, ctx)
}

// requestIntakeQuestion makes one LLM call for the next intake question.
// extraNote, when non-empty, is appended to the user prompt (used for the
// repeat-avoidance retry). ok=false means the call failed or the response
// couldn't be parsed - the caller should fall back.
func (e *LLMAIEngine) requestIntakeQuestion(categoryCode string, ctx IntakeContext, extraNote string) (message string, done bool, ok bool) {
	user := fmt.Sprintf(
		"Категория: %s\n\nЧто уже известно (описание клиента + его ответы):\n%s\n\nУже заданные вопросы:\n%s%s",
		categoryDisplayName(categoryCode),
		orDash(ctx.KnownText),
		listOrDash(ctx.Asked),
		extraNote,
	)

	raw, err := e.chat(context.Background(), intakeSystemPrompt, user)
	if err != nil {
		log.Printf("ai engine: NextQuestion LLM call failed, falling back to rule-based engine: %v", err)
		return "", false, false
	}

	parsed, err := parseIntakeJSON(raw)
	if err != nil {
		log.Printf("ai engine: could not parse LLM intake response %q: %v", raw, err)
		return "", false, false
	}
	if parsed.Done {
		return "", true, true
	}
	msg := strings.TrimSpace(parsed.Message)
	if msg == "" {
		return "", true, true
	}
	return msg, false, true
}

const adviceSystemPrompt = `Ты - ИИ-ассистент юридической платформы в Казахстане. На основе информации о деле клиента дай короткую практическую рекомендацию (3-5 предложений, простым языком, без воды): что сделать в первую очередь, какие документы собрать, нужно ли направить досудебную претензию и куда в целом можно обратиться. Отвечай обычным текстом на русском языке, без JSON и без markdown-разметки.`

// Advice asks the LLM for a short, situation-specific recommendation once
// the intake dialogue is finished.
func (e *LLMAIEngine) Advice(categoryCode string, ctx IntakeContext) string {
	user := fmt.Sprintf("Категория: %s\n\nИнформация по делу:\n%s", categoryDisplayName(categoryCode), orDash(ctx.KnownText))

	raw, err := e.chat(context.Background(), adviceSystemPrompt, user)
	if err != nil {
		log.Printf("ai engine: Advice LLM call failed, falling back to rule-based advice: %v", err)
		return e.MockAIEngine.Advice(categoryCode, ctx)
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return e.MockAIEngine.Advice(categoryCode, ctx)
	}
	return "Совет ИИ: " + raw
}

const followUpSystemPrompt = `Ты - ИИ-ассистент юридической платформы в Казахстане. Клиент уже прошёл уточняющий опрос по своему делу и получил первоначальную рекомендацию. Теперь он задаёт тебе дополнительный вопрос по своей ситуации.

Правила:
- Отвечай по существу, кратко (2-5 предложений), простым языком, по-русски.
- Опирайся только на информацию о деле, данную ниже, и на общие знания о законодательстве Казахстана - не выдумывай факты дела.
- Если вопрос требует разбора конкретных документов дела или выходит за рамки общей информации - прямо скажи, что это стоит обсудить с юристом, который ведёт дело, через чат "Сообщения".
- Отвечай обычным текстом, без markdown и без JSON.`

// AnswerFollowUp answers a free-form question the client asks after the
// structured intake dialogue is already finished, grounded in the whole
// case dialogue so far. Falls back to the rule-based answer on any failure,
// same pattern as NextQuestion/Advice/ExtractEvents.
func (e *LLMAIEngine) AnswerFollowUp(categoryCode string, ctx IntakeContext, question string) string {
	user := fmt.Sprintf("Категория: %s\n\nИнформация по делу:\n%s\n\nВопрос клиента: %s", categoryDisplayName(categoryCode), orDash(ctx.KnownText), question)

	raw, err := e.chat(context.Background(), followUpSystemPrompt, user)
	if err != nil {
		log.Printf("ai engine: AnswerFollowUp LLM call failed, falling back to rule-based answer: %v", err)
		return e.MockAIEngine.AnswerFollowUp(categoryCode, ctx, question)
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return e.MockAIEngine.AnswerFollowUp(categoryCode, ctx, question)
	}
	return raw
}

const summarySystemPrompt = `Ты - ИИ-ассистент юридической платформы в Казахстане. На основе диалога с клиентом составь связное описание его ситуации для юриста, который ещё не читал диалог.

Правила:
- Пиши связным текстом (не маркированным списком, не в формате вопрос-ответ), 4-8 предложений, простым языком, по-русски, от третьего лица ("клиент... ", а не "я...").
- Изложи: в чём суть ситуации, с кем конфликт или проблема, когда это произошло (если известно), что клиент уже предпринял, какого результата хочет добиться.
- Не придумывай факты, которых нет в диалоге, и не включай служебные фразы вроде "клиент ответил на вопрос".
- Отвечай обычным текстом, без markdown и без JSON.`

// Summarize replaces the Mock's raw question/answer dump with a real,
// readable description of the client's situation, written for a lawyer who
// hasn't read the intake dialogue themselves. Falls back to the rule-based
// summary on any failure.
func (e *LLMAIEngine) Summarize(in SummaryInput) string {
	user := fmt.Sprintf("Категория: %s\n\n%s", in.CategoryName, buildSummaryTranscript(in))

	raw, err := e.chat(context.Background(), summarySystemPrompt, user)
	if err != nil {
		log.Printf("ai engine: Summarize LLM call failed, falling back to rule-based summary: %v", err)
		return e.MockAIEngine.Summarize(in)
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return e.MockAIEngine.Summarize(in)
	}
	return raw
}

// buildSummaryTranscript renders everything known about the case (initial
// description, intake Q&A, recovered timeline, documents) as plain text for
// the summary prompt.
func buildSummaryTranscript(in SummaryInput) string {
	var b strings.Builder
	b.WriteString("Исходное описание клиента: ")
	b.WriteString(orDash(in.Case.Description))

	if len(in.IntakeAnswers) > 0 {
		b.WriteString("\n\nДиалог уточняющих вопросов:")
		for _, a := range in.IntakeAnswers {
			b.WriteString("\n")
			if a.Role == models.IntakeRoleAI {
				b.WriteString("Вопрос ИИ: ")
			} else {
				b.WriteString("Ответ клиента: ")
			}
			b.WriteString(a.Body)
		}
	}

	if len(in.Events) > 0 {
		b.WriteString("\n\nИзвестные даты событий:")
		for _, ev := range in.Events {
			fmt.Fprintf(&b, "\n- %s: %s", ev.EventDate.Format("02.01.2006"), ev.Title)
		}
	}

	fmt.Fprintf(&b, "\n\nЗагружено документов: %d.", in.DocCount)
	if len(in.MissingDocs) > 0 {
		fmt.Fprintf(&b, " Вероятно отсутствуют: %s.", strings.Join(in.MissingDocs, ", "))
	}
	return b.String()
}

// questionAlreadyAsked guards against the LLM repeating a question despite
// being told the already-asked list - it catches an exact repeat and a
// word-overlap match. It uses the overlap coefficient (shared words over the
// SMALLER question's word count, not Jaccard's union) because a short
// rephrasing of a long question - or vice versa - can still share almost all
// of its meaningful words while having a low Jaccard score.
func questionAlreadyAsked(candidate string, asked []string) bool {
	normCandidate := normalizeQuestionText(candidate)
	if normCandidate == "" {
		return false
	}
	candidateWords := questionWordSet(normCandidate)
	for _, a := range asked {
		normAsked := normalizeQuestionText(a)
		if normAsked == normCandidate {
			return true
		}
		askedWords := questionWordSet(normAsked)
		if overlapCoefficient(candidateWords, askedWords) >= 0.5 {
			return true
		}
	}
	return false
}

// normalizeQuestionText lowercases and strips punctuation so two questions
// that only differ in wording or punctuation still compare as the same.
func normalizeQuestionText(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) {
			b.WriteRune(r)
		} else {
			b.WriteRune(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// questionWordSet turns normalized text into a set of its "meaningful" words
// (longer than 2 characters, so short connectors like "и"/"на"/"ли" don't
// skew the similarity score).
func questionWordSet(normalized string) map[string]struct{} {
	set := map[string]struct{}{}
	for _, w := range strings.Fields(normalized) {
		if len([]rune(w)) <= 2 {
			continue
		}
		set[w] = struct{}{}
	}
	return set
}

// overlapCoefficient returns the fraction of the smaller set's words that
// also appear in the other set - 1.0 means one question's words are a
// subset of the other's, which happens a lot with LLM rephrasings
// ("Когда это случилось?" vs "Уточните, пожалуйста, когда именно это
// произошло и при каких обстоятельствах?").
func overlapCoefficient(a, b map[string]struct{}) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	inter := 0
	for w := range a {
		if _, ok := b[w]; ok {
			inter++
		}
	}
	smaller := len(a)
	if len(b) < smaller {
		smaller = len(b)
	}
	return float64(inter) / float64(smaller)
}

type eventLLM struct {
	Date        string `json:"date"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

const eventsSystemPrompt = `Ты - ИИ-ассистент юридической платформы в Казахстане. Из диалога между клиентом и интейк-ботом выдели фактические события с датами (что и когда произошло), в хронологическом порядке.

Правила:
- Сегодняшняя дата дана ниже - используй её, чтобы превратить относительные даты ("вчера", "позавчера", "на прошлой неделе", "15 числа", "в понедельник") в конкретные даты в формате YYYY-MM-DD.
- Включай только то, что реально произошло в ситуации клиента (само событие, спор, попытки решить проблему, обращения и т.п.), а не технические шаги вроде "клиент ответил на вопрос".
- Если дату события определить невозможно даже приблизительно - не включай это событие в список.
- Не выдумывай факты, которых нет в диалоге.
- Отвечай СТРОГО в формате JSON-массива без markdown и без пояснений вокруг: [{"date":"YYYY-MM-DD","title":"короткий заголовок","description":"краткое описание"}, ...]. Если событий нет - верни [].`

// ExtractEvents asks the LLM to pull dated events out of the whole intake
// dialogue (not just a single answer), resolving relative dates like
// "вчера" or "15 числа" against today's date. Falls back to the rule-based
// (regex-only) extractor on any failure, same as NextQuestion/Advice.
func (e *LLMAIEngine) ExtractEvents(text string) []EventDraft {
	user := fmt.Sprintf("Сегодняшняя дата: %s\n\nДиалог:\n%s", time.Now().Format("2006-01-02"), orDash(text))

	raw, err := e.chat(context.Background(), eventsSystemPrompt, user)
	if err != nil {
		log.Printf("ai engine: ExtractEvents LLM call failed, falling back to rule-based extraction: %v", err)
		return e.MockAIEngine.ExtractEvents(text)
	}

	events, err := parseEventsJSON(raw)
	if err != nil {
		log.Printf("ai engine: could not parse LLM events response %q: %v", raw, err)
		return e.MockAIEngine.ExtractEvents(text)
	}

	drafts := make([]EventDraft, 0, len(events))
	for _, ev := range events {
		d, err := time.Parse("2006-01-02", strings.TrimSpace(ev.Date))
		if err != nil {
			continue
		}
		title := strings.TrimSpace(ev.Title)
		if title == "" {
			title = "Событие"
		}
		drafts = append(drafts, EventDraft{Date: d, Title: title, Description: strings.TrimSpace(ev.Description)})
	}
	return drafts
}

func parseEventsJSON(raw string) ([]eventLLM, error) {
	cleaned := extractJSONPayload(stripCodeFences(raw), '[', ']')
	var out []eventLLM
	if err := json.Unmarshal([]byte(cleaned), &out); err != nil {
		return nil, fmt.Errorf("unmarshal %q: %w", cleaned, err)
	}
	return out, nil
}

// --- plumbing: a plain OpenAI-compatible chat-completions call ---

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	Temperature float64       `json:"temperature"`
	MaxTokens   int           `json:"max_tokens"`
	// IncludeReasoning turns off a Groq-specific quirk of "reasoning"
	// models (openai/gpt-oss-20b / openai/gpt-oss-120b): by default the
	// model's chain-of-thought can still leak into Content instead of
	// staying in a separate field, which breaks the strict JSON parsing
	// below (NextQuestion/ExtractEvents expect Content to be nothing but
	// JSON). Groq's own docs document this exact flag as the fix. A plain
	// (non-reasoning) model simply ignores an extra field it doesn't
	// recognize, so this is safe to always send.
	IncludeReasoning bool `json:"include_reasoning"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (e *LLMAIEngine) chat(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	reqBody := chatRequest{
		Model: e.model,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		Temperature:      0.4,
		MaxTokens:        400,
		IncludeReasoning: false,
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("encode request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.baseURL+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+e.apiKey)

	resp, err := e.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("call AI API: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read AI API response: %w", err)
	}

	var out chatResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return "", fmt.Errorf("decode AI API response: %w (status %d, body %s)", err, resp.StatusCode, truncateForLog(body))
	}
	if resp.StatusCode != http.StatusOK {
		if out.Error != nil {
			return "", fmt.Errorf("AI API error (status %d): %s", resp.StatusCode, out.Error.Message)
		}
		return "", fmt.Errorf("AI API status %d: %s", resp.StatusCode, truncateForLog(body))
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("AI API returned no choices")
	}
	return out.Choices[0].Message.Content, nil
}

func parseIntakeJSON(raw string) (intakeLLMResponse, error) {
	cleaned := extractJSONPayload(stripCodeFences(raw), '{', '}')
	var out intakeLLMResponse
	if err := json.Unmarshal([]byte(cleaned), &out); err != nil {
		return intakeLLMResponse{}, fmt.Errorf("unmarshal %q: %w", cleaned, err)
	}
	return out, nil
}

// stripCodeFences removes a ```json / ``` markdown fence around raw model
// output - some LLMs wrap JSON in one despite instructions not to.
func stripCodeFences(raw string) string {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.TrimPrefix(cleaned, "```json")
	cleaned = strings.TrimPrefix(cleaned, "```")
	cleaned = strings.TrimSuffix(cleaned, "```")
	return strings.TrimSpace(cleaned)
}

// extractJSONPayload cuts out the substring between the first occurrence of
// open and the matching last occurrence of close (e.g. '{'..'}' for an
// object, '['..']' for an array). Some models - "reasoning" models like
// openai/gpt-oss-120b on Groq in particular - are documented to sometimes
// leak chain-of-thought text before or after the actual JSON despite
// instructions (and despite IncludeReasoning=false) not to, which breaks a
// plain json.Unmarshal of the whole string. Slicing out just the outermost
// bracket pair is a cheap, model-agnostic safety net: if the string is
// already clean JSON this is a no-op (first/last bracket are already the
// string's own edges).
func extractJSONPayload(s string, open, close byte) string {
	start := strings.IndexByte(s, open)
	end := strings.LastIndexByte(s, close)
	if start == -1 || end == -1 || end < start {
		return s
	}
	return s[start : end+1]
}

func orDash(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "(пока ничего не известно)"
	}
	return s
}

func listOrDash(items []string) string {
	if len(items) == 0 {
		return "(пока вопросов не задавалось)"
	}
	return "- " + strings.Join(items, "\n- ")
}

func truncateForLog(b []byte) string {
	const max = 500
	if len(b) > max {
		return string(b[:max]) + "...(truncated)"
	}
	return string(b)
}
