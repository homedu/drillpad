package handlers

import (
	"context"
	"fmt"
	"os"
	"time"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

func QuestionNoteFetch(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	obj, _, quiz, mPath, err := validateUserQuiz(msg.Data, true, true, true)
	if err != nil {
		return nil, err
	}

	qid := GetField(obj, "qid")
	now := time.Now().Format("2006-01-02 15:04:05")

	if !IsUUID(qid) {
		return nil, fmt.Errorf("qid is invalid")
	}

	question_note_file := GetField(mPath, "path_question_note")
	if err := EnsureFile(question_note_file); err != nil {
		return nil, err
	}

	note, err := os.ReadFile(question_note_file)
	if err != nil {
		return nil, err
	}

	return ToJSON(M{
		"status": "success",
		"time":   now,
		"note":   string(note),
		"info":   fmt.Sprintf("Quiz [%s] note file [%s] is fetched", quiz, qid),
	}), nil
}
