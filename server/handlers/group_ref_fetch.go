package handlers

import (
	"context"
	"os"
	"path/filepath"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

func GroupRefFetch(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	params, _, _, mPath, err := validateUserQuiz(msg.Data, true, true, false)
	if err != nil {
		return nil, err
	}

	group := GetField(params, "group")
	if group == "" {
		return ToJSON(M{
			"status":  "success",
			"content": "",
			"info":    "",
		}), nil
	}

	dir_group_ref := GetField(mPath, "dir_group_ref")
	group_ref_file := filepath.Join(dir_group_ref, group+".html")
	content, err := os.ReadFile(group_ref_file)
	if err != nil {
		return nil, err
	}

	return ToJSON(M{
		"status":  "success",
		"content": string(content),
		"info":    "",
	}), nil
}
