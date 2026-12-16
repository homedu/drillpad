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
			return nil, user, "", fmt.Errorf("USER [%s] NOT FOUND", user)
		}
	} else {
		if err := EnsureDir(dir_user); err != nil {
			return nil, user, "", fmt.Errorf("USER [%s] cannot be prepared", user)
		}
	}

	return obj, user, dir_user, nil
}

// return parsed_obj, user, quiz, mPath, error
//
// mPath [key]: dir_user;
//
// mPath [key]: path_quiz; dir_quiz_ref; path_question_note; path_question_prompt; dir_group_ref;
//
// mPath [key]: dir_ans_rec; path_rec_correct; path_rec_incorrect; path_rec_blank; path_ebhs;
//
// mPath [key]: path_rating;
func validateUserQuiz(data []byte, reqUser, reqQuiz, reqQid bool) (M, string, string, M, error) {
	if reqQuiz && !reqUser {
		return nil, "", "", nil, fmt.Errorf("Error Params: Required-Quiz MUST with Required-User")
	}
	if reqQid && (!reqUser || !reqQuiz) {
		return nil, "", "", nil, fmt.Errorf("Error Params: Required-Qid MUST BOTH with Required-User AND Required-Quiz")
	}

	mPath := M{}

	obj, user, dir_user, err := validateUser(data, reqUser)
	if err != nil {
		return nil, user, "", mPath, err
	}

	mPath["dir_user"] = dir_user

	quiz := GetField(obj, "quiz")
	if !SafeSegment(quiz) {
		return nil, user, quiz, mPath, fmt.Errorf("invalid quiz name [%s]", quiz)
	}

	path_quiz := filepath.Join(dir_user, "quiz_bank", quiz+".tsv")
	dir_quiz_ref := filepath.Join(dir_user, "quiz_bank", quiz)
	dir_ans_rec := filepath.Join(dir_user, "answer_record", quiz)
	path_rating := filepath.Join(dir_user, "rating", quiz+".tsv")

	mPath["path_quiz"] = path_quiz
	mPath["dir_quiz_ref"] = dir_quiz_ref
	mPath["dir_ans_rec"] = dir_ans_rec
	mPath["path_rating"] = path_rating

	qid := GetField(obj, "qid")
	if reqQid {
		if !IsUUID(qid) {
			return nil, user, quiz, mPath, fmt.Errorf("INVALID QID")
		}
	}
	if reqQuiz {
		if err := RequireFile(path_quiz); err != nil {
			return nil, user, quiz, mPath, fmt.Errorf("QUIZ [%s] file NOT FOUND for user [%s]", quiz, user)
		}
		if err := RequireDir(dir_quiz_ref); err != nil {
			return nil, user, quiz, mPath, fmt.Errorf("QUIZ [%s] REFERENCE dir NOT FOUND for user [%s]", quiz, user)
		}
		if err := RequireDir(dir_ans_rec); err != nil {
			return nil, user, quiz, mPath, fmt.Errorf("QUIZ [%s] ANSWER RECORD dir NOT FOUND for user [%s]", quiz, user)
		}
		if err := RequireFile(path_rating); err != nil {
			return nil, user, quiz, mPath, fmt.Errorf("QUIZ [%s] RATING file NOT FOUND for user [%s]", quiz, user)
		}
	} else {
		if err := EnsureFile(path_quiz); err != nil {
			return nil, user, quiz, mPath, fmt.Errorf("QUIZ [%s] file cannot be prepared for user [%s]", quiz, user)
		}
		if err := EnsureDir(dir_quiz_ref); err != nil {
			return nil, user, quiz, mPath, fmt.Errorf("QUIZ [%s] REFERENCE dir cannot be prepared for user [%s]", quiz, user)
		}
		if err := EnsureDir(dir_ans_rec); err != nil {
			return nil, user, quiz, mPath, fmt.Errorf("QUIZ [%s] ANSWER RECORD dir cannot be prepared for user [%s]", quiz, user)
		}
		if err := EnsureFile(path_rating); err != nil {
			return nil, user, quiz, mPath, fmt.Errorf("QUIZ [%s] RATING file cannot be prepared for user [%s]", quiz, user)
		}
	}

	mPath["path_question_note"] = filepath.Join(dir_quiz_ref, "question_note", qid+".html")
	mPath["path_question_prompt"] = filepath.Join(dir_quiz_ref, "question_prompt", qid+".html")
	mPath["dir_group_ref"] = filepath.Join(dir_quiz_ref, "group_ref")
	mPath["path_rec_correct"] = filepath.Join(dir_ans_rec, "correct.tsv")
	mPath["path_rec_incorrect"] = filepath.Join(dir_ans_rec, "incorrect.tsv")
	mPath["path_rec_blank"] = filepath.Join(dir_ans_rec, "blank.tsv")
	mPath["path_ebhs"] = filepath.Join(dir_ans_rec, "ebhs.tsv")

	return obj, user, quiz, mPath, nil
}
