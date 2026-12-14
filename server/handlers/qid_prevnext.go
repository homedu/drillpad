package handlers

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

type quizPos struct {
	ID   string `json:"id"`
	Line int    `json:"line"`
}

type QuizNeighbors struct {
	Success bool    `json:"success"`
	Status  string  `json:"status"`
	Error   string  `json:"error,omitempty"`
	Target  quizPos `json:"target"`
	Prev    quizPos `json:"prev"`
	Next    quizPos `json:"next"`
}

// findQuizNeighbors 对应原 awk + jq 脚本:
// 在 quizFile 中按以下优先级(命中第一个满足的行)定位 target:
//  1. 第 1 列 == target
//  2. 第 1 列以 target 结尾
//  3. target 形如 "#N" 时,第 N 行
//
// 返回目标行及其上一行、下一行(首尾循环:第一行的上一行是最后一行,最后一行的下一行是第一行)。
// 未找到时返回 Success=false 的结果,error 为 nil;读文件失败才返回 error。
func findQuizNeighbors(quizFile, target string) (QuizNeighbors, error) {
	f, err := os.Open(quizFile)
	if err != nil {
		return QuizNeighbors{}, err
	}
	defer f.Close()

	// "#N" 形式的行号,解析一次即可
	hashLine := 0
	if rest, ok := strings.CutPrefix(target, "#"); ok && rest != "" && isDigits(rest) {
		hashLine, _ = strconv.Atoi(rest)
	}

	var ids []string // ids[0] 对应第 1 行
	targetIdx := 0   // 1 起,0 表示未找到

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		id, _, _ := strings.Cut(sc.Text(), "\t") // Scanner 已去掉 \r
		ids = append(ids, id)
		nr := len(ids)
		if targetIdx == 0 &&
			(id == target || strings.HasSuffix(id, target) || (hashLine > 0 && nr == hashLine)) {
			targetIdx = nr
		}
	}
	if err := sc.Err(); err != nil {
		return QuizNeighbors{}, fmt.Errorf("读取 %s 失败: %w", quizFile, err)
	}

	if targetIdx == 0 {
		return QuizNeighbors{
			Success: false,
			Status:  "not found",
			Error:   "NOT FOUND: " + target,
		}, nil
	}

	total := len(ids)
	prevIdx := targetIdx - 1
	if targetIdx == 1 {
		prevIdx = total
	}
	nextIdx := targetIdx + 1
	if targetIdx == total {
		nextIdx = 1
	}

	return QuizNeighbors{
		Success: true,
		Status:  "found",
		Target:  quizPos{ids[targetIdx-1], targetIdx},
		Prev:    quizPos{ids[prevIdx-1], prevIdx},
		Next:    quizPos{ids[nextIdx-1], nextIdx},
	}, nil
}

func isDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func QidPrevNext(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	reqQid := false
	obj, _, _, mPath, err := validateUserQuiz(msg.Data, true, true, reqQid)
	if err != nil {
		return nil, err
	}
	path_quiz := GetField(mPath, "path_quiz")
	qid := GetField(obj, "qid")
	now := time.Now().Format("2006-01-02 15:04:05")
	if reqQid {
		if !IsUUID(qid) {
			return nil, fmt.Errorf("qid is invalid")
		}
	}

	result, err := findQuizNeighbors(path_quiz, qid)
	if err != nil {
		return nil, err
	}
	resp, err := json.Marshal(struct {
		QuizNeighbors
		Time string `json:"time"`
	}{
		QuizNeighbors: result,
		Time:          now,
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}
