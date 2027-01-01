package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"
)

type LLMRunner interface {
	Run(ctx context.Context, role, prompt string, cont bool) (string, error)
}

type AskResult struct {
	Reply string
	Role  string
}

type TutorService struct {
	llm              LLMRunner
	mu               sync.Mutex
	currentRole      string
	hasHistory       bool
	lessonTranscript strings.Builder

	reStartExam  *regexp.Regexp
	reExamFailed *regexp.Regexp
}

func NewTutorService(llm LLMRunner) *TutorService {
	return &TutorService{
		llm:          llm,
		currentRole:  "teacher",
		reStartExam:  regexp.MustCompile(`(?s)\[HANDOFF_EXAM:?\s*(.*?)\]`),
		reExamFailed: regexp.MustCompile(`(?s)\[EXAM_FAILED:?\s*(.*?)\]`),
	}
}

func (s *TutorService) Ask(ctx context.Context, prompt string, reset bool) (AskResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if reset {
		s.currentRole = "teacher"
		s.hasHistory = false
		s.lessonTranscript.Reset()
		return AskResult{
			Reply: "Новая сессия. Я твой Учитель, какую тему разберем?",
			Role:  s.currentRole,
		}, nil
	}

	reply, err := s.llm.Run(ctx, s.currentRole, prompt, s.hasHistory)
	if err != nil {
		return AskResult{Role: s.currentRole}, fmt.Errorf("%s: %w", reply, err)
	}
	s.hasHistory = true

	if s.currentRole == "teacher" {
		cleanForTranscript := s.reStartExam.ReplaceAllString(reply, "")
		s.lessonTranscript.WriteString("\n" + strings.TrimSpace(cleanForTranscript) + "\n")
	}

	if match := s.reStartExam.FindStringSubmatch(reply); len(match) > 0 {
		cleanReply := s.reStartExam.ReplaceAllString(reply, "")
		s.currentRole = "examiner"

		examPrompt := "Начни экзамен. Вот ПОЛНЫЙ ТЕКСТ УРОКА, который рассказал Учитель:\n=== НАЧАЛО УРОКА ===\n" +
			s.lessonTranscript.String() +
			"\n=== КОНЕЦ УРОКА ===\nЗадавай вопросы СТРОГО по этому тексту. Задай первый вопрос."

		examStart, err := s.llm.Run(ctx, "examiner", examPrompt, false)
		if err == nil {
			reply = strings.TrimSpace(cleanReply) + "\n\n---\n🎓 ЭКЗАМЕНАТОР:\n" + examStart
		}
	} else if match := s.reExamFailed.FindStringSubmatch(reply); len(match) > 0 {
		feedback := strings.TrimSpace(match[1])
		cleanReply := s.reExamFailed.ReplaceAllString(reply, "")
		s.currentRole = "teacher"

		teacherHelp, err := s.llm.Run(
			ctx,
			"teacher",
			"Ученик не сдал экзамен. Вот что ему нужно подтянуть: "+feedback+". Объясни эти моменты заново на других примерах.",
			false,
		)
		if err == nil {
			s.lessonTranscript.WriteString("\n--- Работа над ошибками ---\n" + teacherHelp + "\n")
			reply = strings.TrimSpace(cleanReply) + "\n\n---\n👨‍🏫 УЧИТЕЛЬ (Работа над ошибками):\n" + teacherHelp
		}
	} else if strings.Contains(reply, "[EXAM_PASSED]") {
		reply = strings.ReplaceAll(reply, "[EXAM_PASSED]", "")
		s.currentRole = "teacher"
		s.hasHistory = false
		s.lessonTranscript.Reset()
	}

	return AskResult{
		Reply: strings.TrimSpace(reply),
		Role:  s.currentRole,
	}, nil
}
