package handlers

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

func GroupRefDelete(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	params, _, _, mPath, err := validateUserQuiz(msg.Data, true, true, false)
	if err != nil && !strings.Contains(err.Error(), "INVALID QID") {
		if strings.Contains(err.Error(), "NOT FOUND") {
			return ToJSON(M{
				"status": "success",
				"info":   "group deleted",
			}), nil
		}
		return nil, err
	}

	dir_group_ref := GetField(mPath, "dir_group_ref")
	group := GetField(params, "group")
	if group == "" {
		return ToJSON(M{
			"status": "success",
			"info":   "group deleted",
		}), nil
	}

	group_ref_file := filepath.Join(dir_group_ref, group+".html")
	err = os.RemoveAll(group_ref_file)
	if err != nil {
		return nil, err
	}
	return ToJSON(M{
		"status": "success",
		"info":   fmt.Sprintf("group [%s] is deleted", group),
	}), nil
}
