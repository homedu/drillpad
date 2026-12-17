package handlers

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

func GroupRefSave(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	obj, _, _, mPath, err := validateUserQuiz(msg.Data, true, true, false)
	if err != nil && !strings.Contains(err.Error(), "INVALID QID") {
		if strings.Contains(err.Error(), "NOT FOUND") {
			return ToJSON("[]"), nil
		}
		return nil, err
	}

	group := GetField(obj, "group")
	if group == "" {
		return ToJSON(M{
			"status": "success",
			"path":   "",
			"info":   "empty group, do nothing",
		}), nil
	}

	content := GetField(obj, "content")
	dir_group_ref := GetField(mPath, "dir_group_ref")
	group_ref_file := filepath.Join(dir_group_ref, group+".html")
	if content == "" {
		os.RemoveAll(group_ref_file)
		return ToJSON(M{
			"status": "success",
			"path":   "",
			"info":   "group ref file deleted",
		}), nil
	}
	if err := os.WriteFile(group_ref_file, []byte(content), 0644); err != nil {
		return ToJSON(M{
			"status": "fail",
			"path":   "",
			"info":   "group ref file saved error",
		}), err
	}
	return ToJSON(M{
		"status": "success",
		"path":   group_ref_file,
		"info":   "group ref file saved.",
	}), err
}
