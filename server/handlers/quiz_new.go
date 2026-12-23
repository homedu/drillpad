package handlers

import (
	"context"
	"fmt"
	"strings"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

func QuizNew(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	_, _, quiz, _, err := validateUserQuiz(msg.Data, true, false, false)
	if err != nil && !strings.Contains(err.Error(), "INVALID QID") {
		return ToJSON(M{
			"status": "fail",
			"time":   NowS(),
			"info":   err.Error(),
		}), err
	}
	return ToJSON(M{
		"status": "success",
		"time":   NowS(),
		"info":   fmt.Sprintf("quiz [%s] is already", quiz),
	}), nil
}
