package handlers

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

// findQuizLine 对应原脚本:返回第 1 列等于 qid 的第一行(整行原文)。
// found 表示是否找到; 文件无法打开时返回错误。
func findQuizLine(quizFile, qid string) (line string, found bool, err error) {
	f, err := os.Open(quizFile)
	if err != nil {
		return "", false, err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		text := sc.Text()
		if id, _, _ := strings.Cut(text, "\t"); id == qid {
			return text, true, nil // 对应 print; exit
		}
	}
	if err := sc.Err(); err != nil {
		return "", false, fmt.Errorf("读取 %s 失败: %w", quizFile, err)
	}
	return "", false, nil
}

func QuestionFetch(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	obj, _, _, mPath, err := validateUserQuiz(msg.Data, true, true, true)
	if err != nil {
		return nil, err
	}
	path_quiz := GetField(mPath, "path_quiz")
	qid := GetField(obj, "qid")
	now := time.Now().Format("2006-01-02 15:04:05")
	if !IsUUID(qid) {
		return nil, fmt.Errorf("qid is invalid")
	}
	line, found, err := findQuizLine(path_quiz, qid)
	if err != nil {
		return nil, err
	}

	s := "is"
	if !found {
		s = "isn't"
	}
	return ToJSON(M{
		"status":        "success",
		"found":         found,
		"time":          now,
		"question_line": line,
		"info":          fmt.Sprintf("Question %s found by id [%s]", s, qid),
	}), nil
}
