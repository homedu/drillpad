package handlers

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

func QuizDelete(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	now := time.Now().Format("2006-01-02 15:04:05")
	_, _, quiz, mPath, err := validateUserQuiz(msg.Data, true, true, false)
	if err != nil && !strings.Contains(err.Error(), "INVALID QID") {
		if ContainsAll(err.Error(), "QUIZ", "NOT FOUND") {
			return ToJSON(M{
				"status": "success",
				"time":   now,
				"info":   fmt.Sprintf("Quiz [%s] has been deleted", quiz),
			}), nil
		}
		return nil, err
	}

	path_quiz := GetField(mPath, "path_quiz")
	dir_quiz_ref := GetField(mPath, "dir_quiz_ref")
	dir_ans_rec := GetField(mPath, "dir_ans_rec")
	path_rating := GetField(mPath, "path_rating")

	err = os.Remove(path_quiz)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			fmt.Println("文件原本就不存在")
		} else {
			fmt.Printf("删除失败: %v\n", err)
		}
		return nil, err
	} else {
		err = os.RemoveAll(dir_quiz_ref)
		if err != nil {
			return nil, err
		}
		err = os.RemoveAll(dir_ans_rec)
		if err != nil {
			return nil, err
		}
		err = os.RemoveAll(path_rating)
		if err != nil {
			return nil, err
		}
	}

	return ToJSON(M{
		"status": "success",
		"time":   now,
		"info":   fmt.Sprintf("Quiz [%s] has been deleted", quiz),
	}), nil
}
