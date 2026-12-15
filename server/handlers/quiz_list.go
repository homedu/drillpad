package handlers

import (
	"context"
	"encoding/json"
	"path/filepath"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

func QuizList(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	_, _, dir_user, err := validateUser(msg.Data, true)
	if err != nil {
		return nil, err
	}
	dir_quiz_bank := filepath.Join(dir_user, "quiz_bank")
	if err := EnsureDir(dir_quiz_bank); err != nil {
		return nil, err
	}
	quizzes, err := ListDeepFiles(dir_quiz_bank, true, ".tsv")
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(quizzes)
	if err != nil {
		return nil, err
	}
	return data, nil
}
