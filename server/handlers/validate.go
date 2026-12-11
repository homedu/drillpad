package handlers

import (
	"encoding/json"
	"fmt"
	"path/filepath"

	. "github.com/homedu/quiz-drill-pad/server/utils"
)

func validateUser(data []byte, reqUser bool) (M, string, string, error) {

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
			return nil, user, "", fmt.Errorf("user [%s] NOT FOUND", user)
		}
	} else {
		if err := EnsureDir(dir_user); err != nil {
			return nil, user, "", fmt.Errorf("user [%s] cannot be prepared", user)
		}
	}

	return obj, user, dir_user, nil
}

// return parsed_obj, user, dir_user, quiz, path_quiz, dir_quiz_ref, dir_ans_rec, path_rating, error
func validateUserQuiz(data []byte, reqUser, reqQuiz bool) (M, string, string, string, string, string, string, string, error) {

	if reqQuiz && !reqUser {
		return nil, "", "", "", "", "", "", "", fmt.Errorf("Error Params: Required-Quiz MUST with Required-User")
	}

	obj, user, dir_user, err := validateUser(data, reqUser)
	if err != nil {
		return nil, user, "", "", "", "", "", "", err
	}

	quiz := GetField(obj, "quiz")
	if !SafeSegment(quiz) {
		return nil, user, dir_user, quiz, "", "", "", "", fmt.Errorf("invalid quiz name [%s]", quiz)
	}

	path_quiz := filepath.Join(dir_user, "quiz_bank", quiz+".tsv")
	dir_quiz_ref := filepath.Join(dir_user, "quiz_bank", quiz)
	dir_ans_rec := filepath.Join(dir_user, "answer_record", quiz)
	path_rating := filepath.Join(dir_user, "rating", quiz+".tsv")

	if reqQuiz {
		if err := RequireFile(path_quiz); err != nil {
			return nil, user, dir_user, quiz, "", "", "", "", fmt.Errorf("QUIZ [%s] NOT FOUND for user [%s]", quiz, user)
		}
		if err := RequireDir(dir_quiz_ref); err != nil {
			return nil, user, dir_user, quiz, "", "", "", "", fmt.Errorf("QUIZ [%s] REFERENCE NOT FOUND for user [%s]", quiz, user)
		}
		if err := RequireDir(dir_ans_rec); err != nil {
			return nil, user, dir_user, quiz, "", "", "", "", fmt.Errorf("QUIZ [%s] ANSWER RECORD NOT FOUND for user [%s]", quiz, user)
		}
		if err := RequireFile(path_rating); err != nil {
			return nil, user, dir_user, quiz, "", "", "", "", fmt.Errorf("QUIZ [%s] RATING FILE NOT FOUND for user [%s]", quiz, user)
		}
	} else {
		if err := EnsureFile(path_quiz); err != nil {
			return nil, user, dir_user, quiz, "", "", "", "", fmt.Errorf("QUIZ [%s] cannot be prepared for user [%s]", quiz, user)
		}
		if err := EnsureDir(dir_quiz_ref); err != nil {
			return nil, user, dir_user, quiz, "", "", "", "", fmt.Errorf("QUIZ [%s] REFERENCE cannot be prepared for user [%s]", quiz, user)
		}
		if err := EnsureDir(dir_ans_rec); err != nil {
			return nil, user, dir_user, quiz, "", "", "", "", fmt.Errorf("QUIZ [%s] ANSWER RECORD cannot be prepared for user [%s]", quiz, user)
		}
		if err := EnsureFile(path_rating); err != nil {
			return nil, user, dir_user, quiz, "", "", "", "", fmt.Errorf("QUIZ [%s] RATING FILE cannot be prepared for user [%s]", quiz, user)
		}
	}

	return obj, user, dir_user, quiz, path_quiz, dir_quiz_ref, dir_ans_rec, path_rating, nil
}
