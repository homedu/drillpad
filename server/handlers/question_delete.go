package handlers

import (
	"context"
	"fmt"
	"os"
	"time"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

func QuestionDelete(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	obj, _, quiz, mPath, err := validateUserQuiz(msg.Data, true, true, true)
	if err != nil {
		return nil, err
	}

	qid := GetField(obj, "qid")
	now := time.Now().Format("2006-01-02 15:04:05")
	if !IsUUID(qid) {
		return nil, fmt.Errorf("qid is invalid")
	}

	path_quiz := GetField(mPath, "path_quiz")
	if n, err := DeleteRowsByValuesTSV(path_quiz, 1, qid); err != nil || n > 1 {
		return nil, fmt.Errorf("error occurred from deleting quiz.tsv")
	}

	file_rec_correct := GetField(mPath, "path_rec_correct")
	if n, err := DeleteRowsByValuesTSV(file_rec_correct, 1, qid); err != nil || n > 1 {
		return nil, fmt.Errorf("error occurred from deleting CORRECT record")
	}

	file_rec_incorrect := GetField(mPath, "path_rec_incorrect")
	if n, err := DeleteRowsByValuesTSV(file_rec_incorrect, 1, qid); err != nil || n > 1 {
		return nil, fmt.Errorf("error occurred from deleting INCORRECT record")
	}

	file_rec_blank := GetField(mPath, "path_rec_blank")
	if n, err := DeleteRowsByValuesTSV(file_rec_blank, 1, qid); err != nil || n > 1 {
		return nil, fmt.Errorf("error occurred from deleting BLANK record")
	}

	file_ebhs := GetField(mPath, "path_ebhs")
	if n, err := DeleteRowsByValuesTSV(file_ebhs, 1, qid); err != nil || n > 1 {
		return nil, fmt.Errorf("error occurred from deleting record EBHS")
	}

	path_rating := GetField(mPath, "path_rating")
	if n, err := DeleteRowsByValuesTSV(path_rating, 1, qid); err != nil || n > 1 {
		return nil, fmt.Errorf("error occurred from deleting RATING file")
	}

	file_question_note := GetField(mPath, "path_question_note")
	if err := os.RemoveAll(file_question_note); err != nil {
		return nil, fmt.Errorf("error occurred from deleting question NOTE file")
	}

	file_question_prompt := GetField(mPath, "path_question_prompt")
	if err := os.RemoveAll(file_question_prompt); err != nil {
		return nil, fmt.Errorf("error occurred from deleting question PROMPT file")
	}

	return ToJSON(M{
		"status": "success",
		"time":   now,
		"info":   fmt.Sprintf("Question [%s] is deleted in Quiz [%s]", qid, quiz),
	}), nil
}
