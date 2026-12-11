package handlers

import (
	"context"
	"fmt"
	"time"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

func QuizNew(ctx context.Context, msg *nats.Msg) ([]byte, error) {

	now := time.Now().Format("2006-01-02 15:04:05")

	_, _, _, quiz, _, _, _, _, err := validateUserQuiz(msg.Data, true, false)
	if err != nil {
		resp := ToJSON(M{
			"status": "fail",
			"time":   now,
			"info":   err.Error(),
		})
		return resp, err
	}

	resp := ToJSON(M{
		"status": "success",
		"time":   now,
		"info":   fmt.Sprintf("quiz [%s] is already", quiz),
	})
	return resp, nil
}
