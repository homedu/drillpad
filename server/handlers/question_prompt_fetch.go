package handlers

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

func QuestionPromptFetch(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	obj, _, _, quiz, _, dir_quiz_ref, _, _, err := validateUserQuiz(msg.Data, true, false)
	if err != nil {
		return nil, err
	}

	qid := GetField(obj, "qid")
	now := time.Now().Format("2006-01-02 15:04:05")

	if !IsUUID(qid) {
		return nil, fmt.Errorf("qid is invalid")
	}

	question_prompt_file := filepath.Join(dir_quiz_ref, "question_prompt", qid+".html")
	if err := EnsureFile(question_prompt_file); err != nil {
		return nil, err
	}

	prompt, err := os.ReadFile(question_prompt_file)
	if err != nil {
		return nil, err
	}

	resp := ToJSON(M{
		"status": "success",
		"time":   now,
		"prompt": string(prompt),
		"info":   fmt.Sprintf("Quiz [%s] prompt file [%s] is fetched", quiz, qid),
	})
	return resp, nil
}
