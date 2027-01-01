package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
)

type AskRequest struct {
	Prompt string `json:"prompt"`
	Reset  bool   `json:"reset"`
}

type AskResponse struct {
	Reply string `json:"reply,omitempty"`
	Role  string `json:"role"`
	Error string `json:"error,omitempty"`
}

var (
	mu               sync.Mutex
	currentRole      = "teacher"
	hasHistory       = false
	lessonTranscript strings.Builder

	reStartExam  = regexp.MustCompile(`(?s)\[HANDOFF_EXAM:?\s*(.*?)\]`)
	reExamFailed = regexp.MustCompile(`(?s)\[EXAM_FAILED:?\s*(.*?)\]`)
)

func runPi(role, prompt string, cont bool) (string, error) {
	roleFile := "roles/" + role + ".md"
	args := []string{"-p", "--no-tools", "--system-prompt", roleFile}
	if cont {
		args = append(args, "-c")
	}
	args = append(args, prompt)

	cmd := exec.Command("pi", args...)
	cmd.Env = append(os.Environ(), "HOME=/root")
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func mainSave() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})

	http.HandleFunc("/api/ask", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req AskRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		mu.Lock()
		defer mu.Unlock()

		if req.Reset {
			currentRole = "teacher"
			hasHistory = false
			lessonTranscript.Reset()
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			json.NewEncoder(w).Encode(AskResponse{Reply: "Новая сессия. Я твой Учитель, какую тему разберем?", Role: currentRole})
			return
		}

		reply, err := runPi(currentRole, req.Prompt, hasHistory)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err != nil {
			json.NewEncoder(w).Encode(AskResponse{Error: reply + " (" + err.Error() + ")", Role: currentRole})
			return
		}
		hasHistory = true

		if currentRole == "teacher" {
			cleanForTranscript := reStartExam.ReplaceAllString(reply, "")
			lessonTranscript.WriteString("\n" + strings.TrimSpace(cleanForTranscript) + "\n")
		}

		if match := reStartExam.FindStringSubmatch(reply); len(match) > 0 {
			cleanReply := reStartExam.ReplaceAllString(reply, "")
			currentRole = "examiner"

			examPrompt := "Начни экзамен. Вот ПОЛНЫЙ ТЕКСТ УРОКА, который рассказал Учитель:\n=== НАЧАЛО УРОКА ===\n" +
				lessonTranscript.String() +
				"\n=== КОНЕЦ УРОКА ===\nЗадавай вопросы СТРОГО по этому тексту. Задай первый вопрос."

			examStart, err := runPi("examiner", examPrompt, false)
			if err == nil {
				reply = strings.TrimSpace(cleanReply) + "\n\n---\n🎓 ЭКЗАМЕНАТОР:\n" + examStart
			}
		} else if match := reExamFailed.FindStringSubmatch(reply); len(match) > 0 {
			feedback := strings.TrimSpace(match[1])
			cleanReply := reExamFailed.ReplaceAllString(reply, "")
			currentRole = "teacher"
			teacherHelp, err := runPi("teacher", "Ученик не сдал экзамен. Вот что ему нужно подтянуть: "+feedback+". Объясни эти моменты заново на других примерах.", false)
			if err == nil {
				lessonTranscript.WriteString("\n--- Работа над ошибками ---\n" + teacherHelp + "\n")
				reply = strings.TrimSpace(cleanReply) + "\n\n---\n👨‍🏫 УЧИТЕЛЬ (Работа над ошибками):\n" + teacherHelp
			}
		} else if strings.Contains(reply, "[EXAM_PASSED]") {
			reply = strings.ReplaceAll(reply, "[EXAM_PASSED]", "")
			currentRole = "teacher"
			hasHistory = false
			lessonTranscript.Reset()
		}

		json.NewEncoder(w).Encode(AskResponse{Reply: strings.TrimSpace(reply), Role: currentRole})
	})

	log.Println("Контейнерный тренажер запущен на 0.0.0.0:8086")
	log.Fatal(http.ListenAndServe("0.0.0.0:8086", nil))
}
