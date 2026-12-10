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
	"uuid"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

const (
	iQuestion    = 16 // 0-15 保留给 qid、type 等
	questionSize = 1  // question 前插入 "Q:"
)

type Question struct {
	ID                string
	Type              string
	Group             string
	Text              string
	Options           string // 以 \t 分隔
	Answers           string // 以 \t 分隔
	Skills            string // 以 \t 分隔
	RefID             string
	PrevID            string
	NextID            string
	PromptID          string
	QuestionFieldType string
	EvalMode          string
}

// 等价于 awk 中 split() 后 size==0 时按 1 处理:
// strings.Split("", "\t") 返回 [""],长度本来就是 1。
func fieldCount(s string) int {
	return len(strings.Split(s, "\t"))
}

// 等价于 awk 的 `$4 + 0`:取不到数字就当 0
func atoi0(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0
	}
	return n
}

func (q *Question) record(groupIdx string) string {
	iOption := iQuestion + questionSize + 1
	iAnswer := iOption + fieldCount(q.Options) + 1
	iSkill := iAnswer + fieldCount(q.Answers) + 1
	fields := []string{
		q.ID, q.Type, q.Group, groupIdx,
		strconv.Itoa(iQuestion), strconv.Itoa(iOption),
		strconv.Itoa(iAnswer), strconv.Itoa(iSkill),
		q.QuestionFieldType,
		q.RefID, q.PrevID, q.NextID, q.PromptID, "", q.EvalMode,
		"Q:", q.Text,
		"O:", q.Options,
		"A:", q.Answers,
		"S:", q.Skills,
	}
	return strings.Join(fields, "\t")
}

func readLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var lines []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024) // 防止长行报错
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	return lines, sc.Err()
}

// UpsertQuestion:qid 存在则替换(所有匹配行),不存在则追加到末尾
func UpsertQuestion(file string, q Question) error {
	lines, err := readLines(file)
	if err != nil {
		return err
	}

	// 记录每个 group(第3列)对应的 group_idx(第4列)最大值
	maxIdx := make(map[string]int)
	for _, line := range lines {
		p := strings.Split(line, "\t")
		if len(p) < 3 || p[2] == "" {
			continue
		}
		idx := 0
		if len(p) >= 4 {
			idx = atoi0(p[3])
		}
		if cur, ok := maxIdx[p[2]]; !ok || idx > cur {
			maxIdx[p[2]] = idx
		}
	}

	nextGroupIdx := func(group string) int {
		if group == "" {
			return 0
		}
		if m, ok := maxIdx[group]; ok {
			return m + 1
		}
		return 1
	}

	found := false
	out := make([]string, 0, len(lines)+1)

	for _, line := range lines {
		p := strings.Split(line, "\t")
		if p[0] != q.ID {
			out = append(out, line)
			continue
		}
		found = true

		oldGroup, oldIdx := "", "0"
		if len(p) >= 3 {
			oldGroup = p[2]
		}
		if len(p) >= 4 {
			oldIdx = p[3]
		}

		// 编辑时:group 变了才重新分配 group_idx,没变则保持原值
		groupIdx := oldIdx
		if q.Group != oldGroup {
			groupIdx = strconv.Itoa(nextGroupIdx(q.Group))
		}
		out = append(out, q.record(groupIdx))
	}

	// 新建:总是分配 group_idx
	if !found {
		out = append(out, q.record(strconv.Itoa(nextGroupIdx(q.Group))))
	}

	return writeAtomic(file, out)
}

// 先写临时文件再 rename, 避免写一半文件损坏
func writeAtomic(path string, lines []string) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".quizbank-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // rename 成功后这里是无害的 no-op

	w := bufio.NewWriter(tmp)
	for _, l := range lines {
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
	if st, err := os.Stat(path); err == nil {
		_ = os.Chmod(tmpName, st.Mode())
	}
	return os.Rename(tmpName, path)
}

func QuizMake(ctx context.Context, msg *nats.Msg) ([]byte, error) {

	now := time.Now().Format("2006-01-02 15:04:05")
	action := "edited"
	q := Question{}

	obj, _, _, _, quiz_file, err := validateUserQuiz(msg.Data, true, false)
	if err != nil {
		resp := ToJSON(M{
			"status": "fail",
			"time":   now,
			"info":   err.Error(),
		})
		return resp, nil
	}

	qid := GetField(obj, "question_id")
	if qid == "" {
		q.ID = uuid.New().String()
		action = "created"
	} else {
		if _, err := uuid.Parse(qid); len(qid) != 36 || err != nil {
			resp := ToJSON(M{
				"status":      "fail",
				"action":      action,
				"question_id": "",
				"time":        now,
				"info":        fmt.Sprintf("Question ID [%s] is invalid GUID", qid),
			})
			return resp, nil
		}
		q.ID = qid
	}
	q.Type = GetField(obj, "question_type", "UNKNOWN")
	q.Group = GetField(obj, "group")
	q.Text = strings.Trim(GetField(obj, "question"), "\"")
	q.Options = GetField(obj, "options")
	q.Answers = GetField(obj, "answers")
	q.Skills = GetField(obj, "skills")
	q.RefID = GetField(obj, "ref_id")
	q.PrevID = GetField(obj, "prev_id")
	q.NextID = GetField(obj, "next_id")
	q.PromptID = GetField(obj, "prompt_id")
	q.QuestionFieldType = GetField(obj, "question_field_type", "TXT")
	q.EvalMode = GetField(obj, "eval_mode", "OBJ")

	if err := UpsertQuestion(quiz_file, q); err != nil {
		resp := ToJSON(M{
			"status":      "fail",
			"action":      action,
			"question_id": "",
			"time":        now,
			"info":        err.Error(),
		})
		return resp, nil
	}

	if _, err := GroupSortTSV(quiz_file, 3, 4, true); err != nil {
		resp := ToJSON(M{
			"status":      "fail",
			"action":      action,
			"question_id": q.ID,
			"time":        now,
			"info":        err.Error(),
		})
		return resp, nil
	}

	resp := ToJSON(M{
		"status":      "success",
		"action":      action,
		"question_id": q.ID,
		"time":        now,
		"info":        "",
	})
	return resp, nil
}
