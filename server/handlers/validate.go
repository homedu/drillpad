package handlers

import (
	"encoding/json"
	"fmt"
	"path/filepath"

	. "github.com/homedu/quiz-drill-pad/server/utils"
)

type PARSED map[string]any

func validateUser(data []byte, reqUser bool) (PARSED, string, string, error) {

	if IsReadableScalar(data) {
		data = ToJSON(M{
			"user": string(data),
		})
	}

	var parsed any
	if err := json.Unmarshal(data, &parsed); err != nil || parsed == nil || parsed == false {
		return nil, "", "", fmt.Errorf("invalid body data as JSON")
	}

	// 非对象(如数组/数字)时,jq 取字段会失败 -> 两个值都为空
	obj, _ := parsed.(map[string]any)
	user := GetField(obj, "user") // TODO: 实际应从 token 中提取

	if !SafeSegment(user) {
		return nil, user, "", fmt.Errorf("invalid user name [%s]", user)
	}

	dir_user := filepath.Join("..", "users", user)
	if reqUser {
		if err := RequireDir(dir_user); err != nil {
			return nil, user, "", fmt.Errorf("user [%s] not found", user)
		}
	} else {
		if err := EnsureDir(dir_user); err != nil {
			return nil, user, "", fmt.Errorf("user [%s] cannot be prepared", user)
		}
	}

	return obj, user, dir_user, nil
}

// return parsed_obj, user, dir_user, quiz, quiz_file, error
func validateUserQuiz(data []byte, reqUser, reqQuiz bool) (PARSED, string, string, string, string, error) {

	if reqQuiz && !reqUser {
		return nil, "", "", "", "", fmt.Errorf("Error Params: Required-Quiz MUST with Required-User")
	}

	obj, user, dir_user, err := validateUser(data, reqUser)
	if err != nil {
		return nil, user, "", "", "", err
	}

	quiz := GetField(obj, "quiz")
	if !SafeSegment(quiz) {
		return nil, user, dir_user, quiz, "", fmt.Errorf("invalid quiz name [%s]", quiz)
	}

	quiz_file := filepath.Join(dir_user, "quiz_bank", quiz+".tsv")
	if reqQuiz {
		if err := RequireFile(quiz_file); err != nil {
			return nil, user, dir_user, quiz, "", fmt.Errorf("quiz [%s] not found for user [%s]", quiz, user)
		}
	} else {
		if err := EnsureFile(quiz_file); err != nil {
			return nil, user, dir_user, quiz, "", fmt.Errorf("quiz [%s] cannot be prepared for user [%s]", quiz, user)
		}
	}

	return obj, user, dir_user, quiz, quiz_file, nil
}
