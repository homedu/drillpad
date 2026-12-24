package handlers

import (
	"context"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

func GroupRefList(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	_, _, _, mPath, err := validateUserQuiz(msg.Data, true, true, false)
	if err != nil {
		if ContainsAll(err.Error(), "QUIZ", "NOT FOUND") {
			return ToJSON("[]"), nil
		}
		return nil, err
	}

	dir_group_ref := GetField(mPath, "dir_group_ref")
	list, err := ListDeepFileNames(dir_group_ref, true, ".html")
	if err != nil {
		return nil, err
	}
	return ToJSON(list), nil
}
