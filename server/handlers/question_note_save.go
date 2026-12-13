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

func QuestionNoteSave(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	obj, _, _, quiz, _, dir_quiz_ref, _, _, err := validateUserQuiz(msg.Data, true, false)
	if err != nil {
		return nil, err
	}

	qid := GetField(obj, "qid")
	note := GetField(obj, "note")
	now := time.Now().Format("2006-01-02 15:04:05")

	if !IsUUID(qid) {
		return nil, fmt.Errorf("qid is invalid")
	}

	question_note_file := filepath.Join(dir_quiz_ref, "question_note", qid+".html")
	if err := EnsureFile(question_note_file); err != nil {
		return nil, err
	}

	if note == "" {
		if os.RemoveAll(question_note_file) == nil {
			resp := ToJSON(M{
				"status": "success",
				"path":   "",
				"time":   now,
				"info":   fmt.Sprintf("Quiz [%s] note file is removed", quiz),
			})
			return resp, nil
		}
	}

	if os.WriteFile(question_note_file, []byte(note), 0644) == nil {
		resp := ToJSON(M{
			"status": "success",
			"path":   question_note_file,
			"time":   now,
			"info":   fmt.Sprintf("Quiz [%s] note file is saved", quiz),
		})
		return resp, nil
	}

	resp := ToJSON(M{
		"status": "fail",
		"path":   "",
		"time":   now,
		"info":   fmt.Sprintf("Quiz [%s] note file cannot be saved", quiz),
	})
	return resp, nil
}
