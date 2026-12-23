package handlers

import (
	"context"
	"fmt"
	"os"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

func QuestionNoteSave(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	params, _, quiz, mPath, err := validateUserQuiz(msg.Data, true, true, true)
	if err != nil {
		return nil, err
	}

	qid := GetField(params, "qid")
	if !IsUUID(qid) {
		return nil, fmt.Errorf("qid is invalid")
	}

	question_note_file := GetField(mPath, "path_question_note")
	if err := EnsureFile(question_note_file); err != nil {
		return nil, err
	}

	note := GetField(params, "note")
	if note == "" {
		if os.RemoveAll(question_note_file) == nil {
			return ToJSON(M{
				"status": "success",
				"path":   "",
				"time":   NowS(),
				"info":   fmt.Sprintf("Quiz [%s] note file is removed", quiz),
			}), nil
		}
	}

	if os.WriteFile(question_note_file, []byte(note), 0644) == nil {
		return ToJSON(M{
			"status": "success",
			"path":   question_note_file,
			"time":   NowS(),
			"info":   fmt.Sprintf("Quiz [%s] note file is saved", quiz),
		}), nil
	}

	return ToJSON(M{
		"status": "fail",
		"path":   "",
		"time":   NowS(),
		"info":   fmt.Sprintf("Quiz [%s] note file cannot be saved", quiz),
	}), nil
}
