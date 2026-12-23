package handlers

import (
	"context"
	"fmt"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

func AnswerRecord(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	params, _, _, mPath, err := validateUserQuiz(msg.Data, true, true, false)
	if err != nil {
		if ContainsAll(err.Error(), "QUIZ", "NOT FOUND") {
			return ToJSON(M{
				"status": "fail",
				"info":   err.Error(),
				"time":   NowS(),
			}), nil
		}
		return nil, err
	}

	seps := []string{" ", "\t", "\n"}
	ids_correct := GetFieldAsArray[string](params, "correct", seps)
	ids_incorrect := GetFieldAsArray[string](params, "incorrect", seps)
	ids_blank := GetFieldAsArray[string](params, "blank", seps)

	path_quiz := GetField(mPath, "path_quiz")
	rec_correct := GetField(mPath, "path_rec_correct")
	rec_incorrect := GetField(mPath, "path_rec_incorrect")
	rec_blank := GetField(mPath, "path_rec_blank")

	// ID 一致性检查
	ids_quiz, err := ColumnList(path_quiz, 1)
	if err != nil {
		return nil, err
	}

	idsOnlyCor := Difference(ids_correct, ids_quiz)
	idsOnlyInc := Difference(ids_incorrect, ids_quiz)
	idsOnlyBlk := Difference(ids_blank, ids_quiz)

	msg_cor := ""
	if len(idsOnlyCor) > 0 {
		msg_cor = fmt.Sprintf("\nNOT in Quiz BUT in REC_CORRECT: %v", idsOnlyCor)
	}
	msg_inc := ""
	if len(idsOnlyInc) > 0 {
		msg_inc = fmt.Sprintf("\nNOT in Quiz BUT in REC_INCORRECT: %v", idsOnlyInc)
	}
	msg_blk := ""
	if len(idsOnlyBlk) > 0 {
		msg_blk = fmt.Sprintf("\nNOT in Quiz BUT in REC_BLANK: %v", idsOnlyBlk)
	}
	if len(msg_cor+msg_inc+msg_blk) > 0 {
		return ToJSON(M{
			"time":   NowS(),
			"status": "fail",
			"info":   fmt.Sprintf("Rec-IDs are NOT consistent to Quiz-IDs: %s%s%s", msg_cor, msg_inc, msg_blk),
		}), nil
	}

	RecBlank(rec_blank, rec_correct, rec_incorrect, ids_blank...)
	RecCorrect(rec_correct, rec_incorrect, rec_blank, ids_correct...)
	RecIncorrect(rec_incorrect, rec_correct, rec_blank, ids_incorrect...)

	return ToJSON(M{
		"time":   NowS(),
		"status": "success",
		"info":   "answers recorded",
	}), nil
}
