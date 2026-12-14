package handlers

import (
	"bufio"
	"context"
	"fmt"
	"os"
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
	_, user, quiz, mPath, err := validateUserQuiz(msg.Data, true, false, false)
	if err != nil && !strings.Contains(err.Error(), "INVALID QID") {
		return ToJSON(M{
			"status": "fail",
			"skills": []string{},
			"info":   err.Error(),
		}), err
	}
	path_quiz := GetField(mPath, "path_quiz")
	values, err := extractSkills(path_quiz)
	if err != nil {
		return ToJSON(M{
			"status": "fail",
			"skills": []string{},
			"info":   "quiz-file read error",
		}), err
	}
	var info string
	if len(values) == 0 {
		info = fmt.Sprintf("No SKILLS data in quiz '%s' for user '%s'", quiz, user)
	} else {
		info = fmt.Sprintf("%d distinct value(s) in column 'SKILLS'", len(values))
	}
	return ToJSON(M{
		"status": "success",
		"skills": values,
		"info":   info,
	}), nil
}
