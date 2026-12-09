package handlers

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

func extractSkills(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var values []string
	seen := make(map[string]struct{})

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024) // 放宽单行长度上限
	for sc.Scan() {
		line := strings.TrimSuffix(sc.Text(), "\r")
		fields := strings.Split(line, "\t")
		for i, field := range fields {
			if field != "S:" {
				continue
			}
			for _, raw := range fields[i+1:] {
				v := strings.Trim(raw, " \t")
				if v == "" {
					continue
				}
				if _, dup := seen[v]; dup {
					continue
				}
				seen[v] = struct{}{}
				values = append(values, v)
			}
			break
		}
	}
	return values, sc.Err()
}

func SkillList(ctx context.Context, msg *nats.Msg) ([]byte, error) {

	var parsed any
	if err := json.Unmarshal(msg.Data, &parsed); err != nil || parsed == nil || parsed == false {
		resp := ToJSON(M{
			"status": "fail",
			"skills": []string{},
			"info":   "Accept JSON with 'user', 'quiz' fields",
		})
		return resp, nil
	}

	// 非对象(如数组/数字)时,jq 取字段会失败 -> 两个值都为空
	obj, _ := parsed.(map[string]any)
	curUser := GetField(obj, "user") // TODO: 实际应从 token 中提取
	quiz := GetField(obj, "quiz")

	if quiz == "" {
		resp := ToJSON(M{
			"status": "success",
			"skills": []string{},
			"info":   "",
		})
		return resp, nil
	}

	if !SafeSegment(curUser) || !SafeSegment(quiz) {
		resp := ToJSON(M{
			"status": "fail",
			"skills": []string{},
			"info":   "invalid user or quiz name",
		})
		return resp, nil
	}

	quizFile := filepath.Join("..", "users", curUser, "quiz_bank", quiz+".tsv")
	if err := EnsureFile(quizFile); err != nil {
		resp := ToJSON(M{
			"status": "fail",
			"skills": []string{},
			"info":   "quiz-file fetch error",
		})
		return resp, nil
	}

	values, err := extractSkills(quizFile)
	if err != nil {
		resp := ToJSON(M{
			"status": "fail",
			"skills": []string{},
			"info":   "quiz-file read error",
		})
		return resp, nil
	}

	var info string
	if len(values) == 0 {
		info = fmt.Sprintf("No data in quiz '%s' for user '%s'", quiz, curUser)
	} else {
		info = fmt.Sprintf("%d distinct value(s) in column 'SKILLS'", len(values))
	}

	resp := ToJSON(M{
		"status": "success",
		"skills": values,
		"info":   info,
	})
	return resp, nil
}
