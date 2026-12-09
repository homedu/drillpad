package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"time"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

func QuizNew(ctx context.Context, msg *nats.Msg) ([]byte, error) {

	now := time.Now().Format("2006-01-02 15:04:05")

	var parsed any
	if err := json.Unmarshal(msg.Data, &parsed); err != nil || parsed == nil || parsed == false {
		resp := ToJSON(M{
			"status": "fail",
			"time":   now,
			"info":   "Accept JSON with 'user', 'quiz' fields",
		})
		return resp, nil
	}

	// 非对象(如数组/数字)时,jq 取字段会失败 -> 两个值都为空
	obj, _ := parsed.(map[string]any)
	user := GetField(obj, "user") // TODO: 实际应从 token 中提取
	quiz := GetField(obj, "quiz")

	if !SafeSegment(user) || !SafeSegment(quiz) {
		resp := ToJSON(M{
			"status": "fail",
			"time":   now,
			"info":   "invalid user or quiz name",
		})
		return resp, nil
	}

	dir_user := filepath.Join("..", "users", user)
	if err := RequireDir(dir_user); err != nil {
		resp := ToJSON(M{
			"status": "fail",
			"time":   now,
			"info":   fmt.Sprintf("user [%s] not found", user),
		})
		return resp, nil
	}
	if quiz == "" {
		resp := ToJSON(M{
			"status": "fail",
			"time":   now,
			"info":   "quiz name cannot be empty",
		})
		return resp, nil
	}

	quiz_bank_file := filepath.Join(dir_user, "quiz_bank", quiz+".tsv")
	if err := EnsureFile(quiz_bank_file); err != nil {
		resp := ToJSON(M{
			"status": "fail",
			"time":   now,
			"info":   fmt.Sprintf("quiz [%s] created error", quiz),
		})
		return resp, nil
	}
	resp := ToJSON(M{
		"status": "success",
		"time":   now,
		"info":   fmt.Sprintf("quiz [%s] is created or existing", quiz),
	})
	return resp, nil
}
