package handlers

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

// UpsertRating 对应原 awk 脚本:
//   - 第 1 列等于 qid 的行,整行替换为 "qid\trating\ttm\teval"(所有匹配行都替换,不去重)
//   - 其他行原样保留
//   - 没有匹配行时,在末尾追加一行
//
// 原脚本输出到 stdout,由调用方重定向;这里直接原子替换 filePath。
// 文件不存在时视为空文件,会新建。
func UpsertRating(filePath, qid, rating, tm, eval string) error {
	newLine := strings.Join([]string{qid, rating, tm, eval}, "\t")

	var out []string
	found := false

	f, err := os.Open(filePath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if err == nil {
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
		for sc.Scan() {
			line := sc.Text()
			first := line
			if i := strings.IndexByte(line, '\t'); i >= 0 {
				first = line[:i]
			}
			if first == qid {
				found = true
				out = append(out, newLine)
			} else {
				out = append(out, line)
			}
		}
		scErr := sc.Err()
		f.Close()
		if scErr != nil {
			return fmt.Errorf("读取 %s 失败: %w", filePath, scErr)
		}
	}

	if !found {
		out = append(out, newLine)
	}

	// 先写临时文件再 rename,避免写一半损坏原文件
	tmp, err := os.CreateTemp(filepath.Dir(filePath), ".rating-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	w := bufio.NewWriter(tmp)
	for _, l := range out {
		if _, err := w.WriteString(l + "\n"); err != nil {
			tmp.Close()
			return err
		}
	}
	if err := w.Flush(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if st, err := os.Stat(filePath); err == nil {
		_ = os.Chmod(tmpName, st.Mode())
	}
	return os.Rename(tmpName, filePath)
}

func QuestionRate(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	obj, _, quiz, mPath, err := validateUserQuiz(msg.Data, true, true, true)
	if err != nil {
		if ContainsAll(err.Error(), "QUIZ", "NOT FOUND") {
			return ToJSON("[]"), nil
		}
		return nil, err
	}

	path_rating := GetField(mPath, "path_rating")
	qid := GetField(obj, "qid")
	rating := GetField(obj, "rating")
	eval := GetField(obj, "evalMode", "NEED EVAL-MODE")
	now := time.Now().Format("2006-01-02 15:04:05")

	if !IsUUID(qid) {
		return nil, fmt.Errorf("qid is invalid")
	}
	if AtoI0(rating) > 5 || AtoI0(rating) < 0 {
		return nil, fmt.Errorf("rating is invalid")
	}
	if eval != "SUB" && eval != "OBJ" {
		return nil, fmt.Errorf("evalMode is invalid")
	}

	err = UpsertRating(path_rating, qid, rating, now, eval)
	if err != nil {
		return nil, err
	}

	// remove 0 rated lines
	_, err = DeleteRowsByValuesTSV(path_rating, 2, "0", "")
	if err != nil {
		return nil, err
	}

	return ToJSON(M{
		"status":      "success",
		"time":        time.Now().Format("2006-01-02 15:04:05"),
		"quiz":        quiz,
		"question_id": qid,
		"info":        fmt.Sprintf("Question [%s] is rated as [%s]", qid, rating),
	}), nil
}
