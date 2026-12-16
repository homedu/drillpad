package handlers

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

// LoadRatingMap 对应:
//
//	jq -Rn '[inputs | split("\t") | {(.[0]): (.[1] | fromjson? // .[1])}] | add' file
//
// 每行按 Tab 切分,第 1 列作 key,第 2 列作 value:
//   - 第 2 列是合法 JSON(数字、字符串、对象、数组等)时,解析后作为 value
//   - 解析失败,或解析结果为 null / false 时,退回使用原始字符串(jq 的 `//` 会把 null/false 视为假值)
//   - 没有第 2 列时 value 为 nil(JSON 的 null)
//
// 重复的 key 以后出现的行为准(对应 jq 的 add)。
func LoadRatingMap(path string) (M, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	result := make(M)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		fields := strings.Split(sc.Text(), "\t")
		key := fields[0]
		if len(fields) < 2 {
			result[key] = nil // jq: .[1] 为 null
			continue
		}
		raw := fields[1]
		var v any
		if err := json.Unmarshal([]byte(raw), &v); err != nil || v == nil || v == false {
			result[key] = raw // fromjson? 失败,或结果为 null/false -> 取原字符串
		} else {
			result[key] = v
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("读取 %s 失败: %w", path, err)
	}
	return result, nil
}

func QuestionsRateFetch(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	_, _, _, mPath, err := validateUserQuiz(msg.Data, true, true, false)
	if err != nil && !strings.Contains(err.Error(), "INVALID QID") {
		if ContainsAll(err.Error(), "QUIZ", "NOT FOUND") {
			return ToJSON("[]"), nil
		}
		return nil, err
	}
	path_rating := GetField(mPath, "path_rating")
	m, err := LoadRatingMap(path_rating)
	if err != nil {
		return nil, err
	}
	return ToJSON(m), nil
}
