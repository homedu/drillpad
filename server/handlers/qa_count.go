package handlers

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

type QuizStat struct {
	QuestionCount     int `json:"question_count"`
	QuestionSubCount  int `json:"question_sub_count"`
	QuestionObjCount  int `json:"question_obj_count"`
	SubDidCount       int `json:"sub_did_count"`
	SubMasteredCount  int `json:"sub_mastered_count"`
	SubNeed2DoCount   int `json:"sub_need2do_count"`
	ObjCorrectCount   int `json:"obj_correct_count"`
	ObjIncorrectCount int `json:"obj_incorrect_count"`
}

// same as "quiz_fetch"
var needToDoDays = map[int]int{
	1: 60,
	2: 21,
	3: 7,
	4: 3,
	5: 1,
}

// scanLines 逐行回调,文件不存在时视为空(对应 shell 的 [[ -f ]] 判断)。
func scanLines(path string, fn func(line string)) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		fn(sc.Text())
	}
	if err := sc.Err(); err != nil {
		return fmt.Errorf("读取 %s 失败: %w", path, err)
	}
	return nil
}

func countLinesAwk(path string) (int, error) {
	n := 0
	err := scanLines(path, func(string) { n++ })
	return n, err
}

// quizStatOf 对应 quiz_stat:只读统计,文件不存在按 0 处理。
// dirUser 对应 ${DIR_USER}。
func quizStatOf(dirUser, quiz string) (QuizStat, error) {
	quizFile := filepath.Join(dirUser, "quiz_bank", quiz+".tsv")
	recCorrect := filepath.Join(dirUser, "answer_record", quiz, "correct.tsv")
	recIncorrect := filepath.Join(dirUser, "answer_record", quiz, "incorrect.tsv")
	ratingFile := filepath.Join(dirUser, "rating", quiz+".tsv")

	var st QuizStat
	var err error

	if st.ObjCorrectCount, err = countLinesAwk(recCorrect); err != nil {
		return st, err
	}
	if st.ObjIncorrectCount, err = countLinesAwk(recIncorrect); err != nil {
		return st, err
	}

	// 题库:总行数;存在 "SUB" 后紧跟 "Q:" 的行数
	err = scanLines(quizFile, func(line string) {
		st.QuestionCount++
		f := strings.Split(line, "\t")
		for i := 0; i < len(f)-1; i++ {
			if f[i] == "SUB" && f[i+1] == "Q:" {
				st.QuestionSubCount++
				break
			}
		}
	})
	if err != nil {
		return st, err
	}
	st.QuestionObjCount = st.QuestionCount - st.QuestionSubCount

	// 评分文件:三项统计合并为一遍扫描
	now := time.Now()
	err = scanLines(ratingFile, func(line string) {
		f := strings.Split(line, "\t")

		// did / mastered:任一列为 SUB(取第一个 SUB);mastered 要求该列往前第 2 列为 "1"
		subIdx := -1
		for i, v := range f {
			if v == "SUB" {
				subIdx = i
				break
			}
		}
		if subIdx >= 0 {
			st.SubDidCount++
		}
		// awk 的 $(i-2) 在 i-2<=0 时:i=2 → $0 为整行,不会等于 "1";i=1 → $(-1) 报错。此处只处理 i>=3。
		for i, v := range f {
			if v == "SUB" && i >= 2 && f[i-2] == "1" {
				st.SubMasteredCount++
				break
			}
		}

		// need2do:id、评分、时间、em 四列
		if len(f) < 4 || f[0] == "" || f[3] != "SUB" {
			return
		}
		days, ok := needToDoDays[AtoI0(f[1])]
		if !ok {
			return
		}
		ts, err := time.ParseInLocation("2006-01-02 15:04:05", strings.TrimSpace(f[2]), time.Local)
		if err != nil {
			return
		}
		if now.Sub(ts) > time.Duration(days)*24*time.Hour {
			st.SubNeed2DoCount++
		}
	})
	return st, err
}

// quizStatJSON 输出与原脚本一致的 JSON:{ "<quiz>": {...} }
func quizStatJSON(dirUser, quiz string) ([]byte, error) {
	st, err := quizStatOf(dirUser, quiz)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(map[string]QuizStat{quiz: st}, "", "  ")
}

func QACount(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	_, _, quiz, mPath, err := validateUserQuiz(msg.Data, true, true, false)
	if err != nil {
		if !ContainsAll(err.Error(), "*ALL*", "NOT FOUND") {
			return nil, err
		}
	}

	dir_user := GetField(mPath, "dir_user")

	if quiz != "*ALL*" {

		resp, err := quizStatJSON(dir_user, quiz)
		if err != nil {
			return nil, err
		}
		return resp, nil

	} else {

		listB, err := QuizList(ctx, msg)
		if err != nil {
			return nil, err
		}
		list := []string{}
		if err := json.Unmarshal(listB, &list); err != nil {
			return nil, err
		}
		resp := M{}
		for _, q := range list {
			s, err := quizStatJSON(dir_user, q)
			if err != nil {
				return nil, err
			}
			resp_each := M{}
			if err := json.Unmarshal(s, &resp_each); err != nil {
				return nil, err
			}
			resp[q] = resp_each[q]
		}
		return ToJSON(resp), nil
	}
}
