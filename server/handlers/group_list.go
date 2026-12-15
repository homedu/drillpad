package handlers

import (
	"context"
	"fmt"
	"strings"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

func GroupList(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	obj, user, quiz, mPath, err := validateUserQuiz(msg.Data, true, true, false)
	if err != nil {
		if strings.Contains(err.Error(), "NOT FOUND") {
			return ToJSON(M{
				"status": "fail",
				"groups": []string{},
				"info":   err.Error(),
			}), nil
		}
		return nil, err
	}

	grp_col_no := GetField(obj, "group_col_no", "3")
	path_quiz := GetField(mPath, "path_quiz")

	groups, err := ColumnListDist(path_quiz, AtoI0(grp_col_no))
	if err != nil {
		return nil, err
	}

	info := ""
	if len(groups) == 0 {
		info = fmt.Sprintf("No data in quiz [%s] for user [%s]", quiz, user)
	} else {
		info = fmt.Sprintf("%d distinct value(s) in column [%s]", len(groups), grp_col_no)
	}

	return ToJSON(M{
		"status": "success",
		"groups": groups,
		"info":   info,
	}), nil
}
