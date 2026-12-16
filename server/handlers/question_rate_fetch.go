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

// GetRating 对应原脚本:取第 1 列等于 qid 的行的第 2 列(rating)。
// 返回值:
//   - rating: 第一个匹配行的第 2 列;该行没有第 2 列时为 ""
//   - found:  是否找到匹配行
//
// 文件不存在时返回错误。
func GetRating(filePath, qid string) (rating string, found bool, err error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", false, err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		line := sc.Text()
		id, rest, _ := strings.Cut(line, "\t")
		if id != qid {
			continue
		}
		rating, _, _ = strings.Cut(rest, "\t") // 取第 2 列
		return rating, true, nil               // read -r 只读第一行,找到即返回
	}
	if err := sc.Err(); err != nil {
		return "", false, fmt.Errorf("读取 %s 失败: %w", filePath, err)
	}
	return "", false, nil
}

func QuestionRateFetch(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	obj, _, quiz, mPath, err := validateUserQuiz(msg.Data, true, true, true)
	if err != nil && !strings.Contains(err.Error(), "INVALID QID") {
		if ContainsAll(err.Error(), "QUIZ", "NOT FOUND") {
			return ToJSON("[]"), nil
		}
		return nil, err
	}
	path_rating := GetField(mPath, "path_rating")
	qid := GetField(obj, "qid")
	if !IsUUID(qid) {
		return nil, fmt.Errorf("Question ID [%s] is invalid", qid)
	}
	rating, found, err := GetRating(path_rating, qid)
	if err != nil {
		return nil, err
	}
	return ToJSON(M{
		"status":      "success",
		"found":       found,
		"rating":      rating,
		"time":        time.Now().Format("2006-01-02 15:04:05"),
		"quiz":        quiz,
		"question_id": qid,
		"info":        fmt.Sprintf("Question [%s] is rated as [%s]", qid, rating),
	}), nil
}
