package handlers

import (
	"context"
	"fmt"
	"os"
	"time"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

func QuestionPromptSave(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	obj, _, quiz, mPath, err := validateUserQuiz(msg.Data, true, true, true)
	if err != nil {
		return nil, err
	}

	qid := GetField(obj, "qid")
	prompt := GetField(obj, "prompt")
	now := time.Now().Format("2006-01-02 15:04:05")

	if !IsUUID(qid) {
		return nil, fmt.Errorf("qid is invalid")
	}

	question_prompt_file := GetField(mPath, "path_question_prompt")
	if err := EnsureFile(question_prompt_file); err != nil {
		return nil, err
	}

	if prompt == "" {
		if os.RemoveAll(question_prompt_file) == nil {
			return ToJSON(M{
				"status": "success",
				"path":   "",
				"time":   now,
				"info":   fmt.Sprintf("Quiz [%s] prompt file is removed", quiz),
			}), nil
		}
	}

	if os.WriteFile(question_prompt_file, []byte(prompt), 0644) == nil {
		return ToJSON(M{
			"status": "success",
			"path":   question_prompt_file,
			"time":   now,
			"info":   fmt.Sprintf("Quiz [%s] prompt file is saved", quiz),
		}), nil
	}

	return ToJSON(M{
		"status": "fail",
		"path":   "",
		"time":   now,
		"info":   fmt.Sprintf("Quiz [%s] prompt file cannot be saved", quiz),
	}), nil
}
