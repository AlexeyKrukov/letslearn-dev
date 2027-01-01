package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	"sync"
)

type LLMRunner interface {
	Run(ctx context.Context, role, prompt, sessionID string) (string, error)
}

type AskResult struct {
	Reply string
	Role  string
}

type TutorService struct {
	llm              LLMRunner
	mu               sync.Mutex
	currentRole      string
	sessionID        string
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

func newSessionID() (string, error) {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", fmt.Errorf("create session id: %w", err)
	}
	return "letslearn-" + hex.EncodeToString(random[:]), nil
}

func (s *TutorService) Ask(ctx context.Context, prompt string, reset bool) (AskResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if reset {
		s.currentRole = "teacher"
		s.sessionID = ""
		s.lessonTranscript.Reset()
		return AskResult{
			Reply: "Новая сессия. Я твой Учитель, какую тему разберем???",
			Role:  s.currentRole,
		}, nil
	}

	if s.sessionID == "" {
		sessionID, err := newSessionID()
		if err != nil {
			return AskResult{Role: s.currentRole}, err
		}
		s.sessionID = sessionID
	}

	reply, err := s.llm.Run(ctx, s.currentRole, prompt, s.sessionID)
	if err != nil {
		return AskResult{Role: s.currentRole}, fmt.Errorf("%s: %w", reply, err)
	}

	if s.currentRole == "teacher" {
		cleanForTranscript := s.reStartExam.ReplaceAllString(reply, "")
		s.lessonTranscript.WriteString("\n" + strings.TrimSpace(cleanForTranscript) + "\n")
	}

	if match := s.reStartExam.FindStringSubmatch(reply); len(match) > 0 {
		cleanReply := s.reStartExam.ReplaceAllString(reply, "")

		examPrompt := "Начни экзамен. Вот ПОЛНЫЙ ТЕКСТ УРОКА, который рассказал Учитель:\n=== НАЧАЛО УРОКА ===\n" +
			s.lessonTranscript.String() +
			"\n=== КОНЕЦ УРОКА ===\nЗадавай вопросы СТРОГО по этому тексту. Задай первый вопрос."

		examSessionID, err := newSessionID()
		if err != nil {
			return AskResult{Role: s.currentRole}, err
		}
		examStart, err := s.llm.Run(ctx, "examiner", examPrompt, examSessionID)
		if err != nil {
			return AskResult{Role: s.currentRole}, fmt.Errorf("%s: %w", examStart, err)
		}

		s.currentRole = "examiner"
		s.sessionID = examSessionID
		reply = strings.TrimSpace(cleanReply) + "\n\n---\n🎓 ЭКЗАМЕНАТОР:\n" + examStart
	} else if match := s.reExamFailed.FindStringSubmatch(reply); len(match) > 0 {
		feedback := strings.TrimSpace(match[1])
		cleanReply := s.reExamFailed.ReplaceAllString(reply, "")

		teacherSessionID, err := newSessionID()
		if err != nil {
			return AskResult{Role: s.currentRole}, err
		}
		teacherHelp, err := s.llm.Run(
			ctx,
			"teacher",
			"Ученик не сдал экзамен. Вот что ему нужно подтянуть: "+feedback+". Объясни эти моменты заново на других примерах.",
			teacherSessionID,
		)
		if err != nil {
			return AskResult{Role: s.currentRole}, fmt.Errorf("%s: %w", teacherHelp, err)
		}

		s.currentRole = "teacher"
		s.sessionID = teacherSessionID
		s.lessonTranscript.WriteString("\n--- Работа над ошибками ---\n" + teacherHelp + "\n")
		reply = strings.TrimSpace(cleanReply) + "\n\n---\n👨‍🏫 УЧИТЕЛЬ (Работа над ошибками):\n" + teacherHelp
	} else if strings.Contains(reply, "[EXAM_PASSED]") {
		reply = strings.ReplaceAll(reply, "[EXAM_PASSED]", "")
		s.currentRole = "teacher"
		s.sessionID = ""
		s.lessonTranscript.Reset()
	}

	return AskResult{
		Reply: strings.TrimSpace(reply),
		Role:  s.currentRole,
	}, nil
}
