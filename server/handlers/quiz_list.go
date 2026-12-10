package handlers

import (
	"context"
	"encoding/json"
	"path"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

func QuizList(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	_, _, dir_user, err := validateUser(msg.Data, true)
	if err != nil {
		return []byte{}, err
	}
	quiz_bank := path.Join(dir_user, "quiz_bank")
	if err := EnsureDir(quiz_bank); err != nil {
		return []byte{}, err
	}
	quizzes, err := ListSubFiles(quiz_bank, true, ".tsv")
	if err != nil {
		return []byte{}, err
	}
	data, err := json.Marshal(quizzes)
	if err != nil {
		return []byte{}, err
	}
	return data, nil
}
