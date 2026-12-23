package handlers

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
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

func RateQuestion(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	params, _, quiz, mPath, err := validateUserQuiz(msg.Data, true, true, true)
	if err != nil {
		if ContainsAll(err.Error(), "QUIZ", "NOT FOUND") {
			return ToJSON("[]"), nil
		}
		return nil, err
	}

	path_rating := GetField(mPath, "path_rating")
	qid := GetField(params, "qid")
	rating := GetField(params, "rating")
	eval := GetField(params, "evalMode", "NEED EVAL-MODE")

	if !IsUUID(qid) {
		return nil, fmt.Errorf("qid is invalid")
	}
	if AtoI0(rating) > 5 || AtoI0(rating) < 0 {
		return nil, fmt.Errorf("rating is invalid")
	}
	if eval != "SUB" && eval != "OBJ" {
		return nil, fmt.Errorf("evalMode is invalid")
	}

	err = UpsertRating(path_rating, qid, rating, NowS(), eval)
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
		"time":        NowS(),
		"quiz":        quiz,
		"question_id": qid,
		"info":        fmt.Sprintf("Question [%s] is rated as [%s]", qid, rating),
	}), nil
}

// 评分 w -> 过期天数阈值, same as "qa_count"
var ratingThresholdDays = map[int]int{
	1: 60,
	2: 21,
	3: 7,
	4: 3,
	5: 1,
}

// FetchOverdueRatedIDs 读取 TSV 文件 ratingPath(列: id, w, datetime, em, ...),
// 返回满足以下条件的 id 列表:
//   - id 非空
//   - w 是 1~5 之一
//   - em == "SUB"
//   - datetime 能按 "YYYY-MM-DD HH:MM:SS" 解析
//   - now - datetime > 阈值天数(w 对应)
//
// now 作为参数传入,便于测试。
// 时间按本地时区解析(与 awk mktime 一致)。
// 文件不存在时返回 nil, nil(对应原脚本没有处理错误的行为可自行改成返回 err)。
func FetchOverdueRatedIDs(ratingPath string, now time.Time) ([]string, error) {
	f, err := os.Open(ratingPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var ids []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		fields := strings.Split(sc.Text(), "\t")
		if len(fields) < 4 {
			continue // 缺列:id/w/dt/em 都要有(awk 里缺列的 em 为空,同样会被跳过)
		}
		id, wStr, dt, em := fields[0], fields[1], fields[2], fields[3]
		if id == "" || em != "SUB" {
			continue
		}

		w, err := strconv.Atoi(strings.TrimSpace(wStr))
		if err != nil {
			continue
		}
		th, ok := ratingThresholdDays[w]
		if !ok {
			continue
		}
		ts, err := time.ParseInLocation("2006-01-02 15:04:05", strings.TrimSpace(dt), time.Local)
		if err != nil {
			continue
		}
		if now.Sub(ts) > time.Duration(th)*24*time.Hour {
			ids = append(ids, id)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("读取 %s 失败: %w", ratingPath, err)
	}
	return ids, nil
}
