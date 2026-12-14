package handlers

import (
	"context"
	"fmt"
	"strings"
	"time"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

func QuizNew(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	now := time.Now().Format("2006-01-02 15:04:05")
	_, _, quiz, _, err := validateUserQuiz(msg.Data, true, false, false)
	if err != nil && !strings.Contains(err.Error(), "INVALID QID") {
		return ToJSON(M{
			"status": "fail",
			"time":   now,
			"info":   err.Error(),
		}), err
	}
	return ToJSON(M{
		"status": "success",
		"time":   now,
		"info":   fmt.Sprintf("quiz [%s] is already", quiz),
	}), nil
}
