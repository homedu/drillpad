package handlers

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

func QuizByQuestionID(ctx context.Context, msg *nats.Msg) ([]byte, error) {

	obj, _, dir_user, err := validateUser(msg.Data, true)
	if err != nil {
		return nil, err
	}

	qid := GetField(obj, "qid")
	if !IsUUID(qid) {
		return nil, fmt.Errorf("question id [%s] is invalid", qid)
	}

	dir_quiz_bank := filepath.Join(dir_user, "quiz_bank")
	if err := EnsureDir(dir_quiz_bank); err != nil {
		return nil, err
	}

	files, err := ListSubFiles(dir_quiz_bank, false, ".tsv")
	if err != nil {
		return nil, err
	}
	for _, file := range files {
		path_quiz := filepath.Join(dir_quiz_bank, file)
		qid_list, err := ColumnList(path_quiz, 1)
		if err != nil {
			return nil, err
		}
		if slices.Contains(qid_list, qid) {
			resp := ToJSON(M{
				"status": "success",
				"time":   time.Now().Format("2006-01-02 15:04:05"),
				"found":  true,
				"quiz":   strings.TrimSuffix(file, ".tsv"),
				"info":   fmt.Sprintf("Question_ID [%s] is in Quiz [%s]", qid, file),
			})
			return resp, nil
		}
	}

	resp := ToJSON(M{
		"status": "fail",
		"time":   time.Now().Format("2006-01-02 15:04:05"),
		"found":  false,
		"quiz":   "",
		"info":   fmt.Sprintf("Quiz NOT FOUND with Question_ID [%s]", qid),
	})
	return resp, nil
}
