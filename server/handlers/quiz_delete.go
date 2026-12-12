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
	_, _, _, quiz, path_quiz, dir_quiz_ref, dir_ans_rec, path_rating, err := validateUserQuiz(msg.Data, true, true)
	if err != nil {
		if strings.Contains(err.Error(), "NOT FOUND") {
			goto EXIT
		}
		return nil, err
	}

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

EXIT:
	resp := ToJSON(M{
		"status": "success",
		"time":   time.Now().Format("2006-01-02 15:04:05"),
		"info":   fmt.Sprintf("Quiz [%s] has been deleted", quiz),
	})
	return resp, nil
}
