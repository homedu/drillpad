package handlers

import (
	"bufio"
	"context"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
)

// 评分 w -> 过期天数阈值, same as "qa_count"
var ratingThresholdDays = map[int]int{
	1: 60,
	2: 21,
	3: 7,
	4: 3,
	5: 1,
}

// OverdueRatedIDs 读取 TSV 文件 ratingPath(列: id, w, datetime, em, ...),
// 返回满足以下条件的 id 列表:
//   - id 非空
//   - w 是 1~5 之一
//   - em == "SUB"
//   - datetime 能按 "YYYY-MM-DD HH:MM:SS" 解析
//   - now - datetime > 阈值天数(w 对应)
//
// now 作为参数传入,便于测试;传 time.Now() 即可。
// 时间按本地时区解析(与 awk mktime 一致)。
// 文件不存在时返回 nil, nil(对应原脚本没有处理错误的行为可自行改成返回 err)。
func OverdueRatedIDs(ratingPath string, now time.Time) ([]string, error) {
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

type quizRec struct {
	id         string
	typ        string
	group      string
	idxGrp     string
	iQuestion  string
	iOption    string
	iAnswer    string
	iSkill     string
	qFieldType string
	refID      string
	prevID     string
	nextID     string
	promptID   string
	evalMode   string
	question   string
	options    string
	answers    string
	skills     string
}

// at 返回 fields[i](0 起),越界返回 "",对应 awk 中访问不存在的数组元素/字段。
func at(fields []string, i int) string {
	if i < 0 || i >= len(fields) {
		return ""
	}
	return fields[i]
}

// awkSlice 复刻原脚本 slice():下标按 awk 的 1 起算,取 [start, end),用 sep 连接,
// 最后各去掉一个开头/结尾的 sep。
// 保留了原实现的特点:slice_str 为空时不追加分隔符(开头的空元素会被吞掉)。
func awkSlice(arr []string, start, end int, sep string) string {
	if end > len(arr)+1 {
		end = len(arr) + 1 // 防止异常下标导致超长循环
	}
	s := ""
	for i := start; i < end; i++ {
		if s != "" {
			s += sep
		}
		s += at(arr, i-1)
	}
	s = strings.TrimPrefix(s, "\t")
	s = strings.TrimSuffix(s, "\t")
	return s
}

// shuffleTabs 将 s 按 TAB 分段,随机打乱后再用 TAB 连接。
func shuffleTabs(s string) string {
	parts := strings.Split(s, "\t")
	if len(parts) < 2 {
		return s
	}
	rand.Shuffle(len(parts), func(i, j int) { parts[i], parts[j] = parts[j], parts[i] })
	return strings.Join(parts, "\t")
}

// parseQuizLine 解析一行;不满足 NF>=12 且 $1、$2、$5 非空时返回 false。
func parseQuizLine(line string) (quizRec, bool) {
	f := strings.Split(line, "\t")
	n := len(f)
	if n < 12 || f[0] == "" || f[1] == "" || f[4] == "" {
		return quizRec{}, false
	}

	iQ, iO, iA, iS := AtoI0(f[4]), AtoI0(f[5]), AtoI0(f[6]), AtoI0(f[7])

	return quizRec{
		id:         f[0],
		typ:        f[1],
		group:      at(f, 2),
		idxGrp:     at(f, 3),
		iQuestion:  f[4],
		iOption:    at(f, 5),
		iAnswer:    at(f, 6),
		iSkill:     at(f, 7),
		qFieldType: at(f, 8),
		refID:      at(f, 9),
		prevID:     at(f, 10),
		nextID:     at(f, 11),
		promptID:   at(f, 12),
		evalMode:   at(f, 14),

		// arr_line 从 1 起,所以 +1;下面的参数与原 awk 完全一致
		question: at(f, iQ), // 等价于 arr_line[$5+1]
		options:  awkSlice(f, iO+1, iA, "\t"),
		answers:  awkSlice(f, iA+1, iS, "\t"),
		skills:   awkSlice(f, iS+1, n+1, "\t"),
	}, true
}

func (r quizRec) line() string {
	return strings.Join([]string{
		r.id,
		r.typ,
		r.group,
		r.idxGrp,
		r.iQuestion,
		r.iOption,
		r.iAnswer,
		r.iSkill,
		r.qFieldType,
		r.refID,
		r.prevID,
		r.nextID,
		r.promptID,
		"",
		r.evalMode,
		"Q:", r.question,
		"O:", shuffleTabs(r.options),
		"A:", r.answers,
		"S:", r.skills,
	}, "\t")
}

// QuizGen 从 quizFile 中取题写入 quizOutAbs,返回写出的题目数。
//   - idsInc 中的题目:全部写出(按文件顺序),选项随机打乱
//   - idsExc 中的题目:排除(若同时在 idsInc 中,以 idsInc 为准)
//   - 其余为候选题:若 idsInc 题数不足 count,按文件顺序补足到 count
func QuizGen(quizFile, quizOutAbs string, count int, idsInc, idsExc []string) (int, error) {
	incSet := make(map[string]struct{}, len(idsInc))
	for _, id := range idsInc {
		incSet[id] = struct{}{}
	}
	excSet := make(map[string]struct{}, len(idsExc))
	for _, id := range idsExc {
		excSet[id] = struct{}{}
	}

	in, err := os.Open(quizFile)
	if err != nil {
		return 0, err
	}
	defer in.Close()

	var incPool, candPool []quizRec

	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() { // ScanLines 同时处理 \n 与 \r\n,对应 RS="\r?\n"
		rec, ok := parseQuizLine(sc.Text())
		if !ok {
			continue
		}
		if _, ok := incSet[rec.id]; ok {
			incPool = append(incPool, rec)
		} else if _, ok := excSet[rec.id]; ok {
			continue
		} else {
			candPool = append(candPool, rec)
		}
	}
	if err := sc.Err(); err != nil {
		return 0, fmt.Errorf("读取 %s 失败: %w", quizFile, err)
	}

	out := incPool
	if len(out) < count {
		needed := count - len(out)
		if needed > len(candPool) {
			needed = len(candPool)
		}
		out = append(append([]quizRec{}, incPool...), candPool[:needed]...)
	}

	f, err := os.Create(quizOutAbs)
	if err != nil {
		return 0, err
	}
	w := bufio.NewWriter(f)
	for _, r := range out {
		if _, err := w.WriteString(r.line() + "\n"); err != nil {
			f.Close()
			return 0, err
		}
	}
	if err := w.Flush(); err != nil {
		f.Close()
		return 0, err
	}
	if err := f.Close(); err != nil {
		return 0, err
	}
	return len(out), nil
}

func QuizFetch(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	obj, user, quiz, mPath, err := validateUserQuiz(msg.Data, true, false, false)
	if err != nil && !strings.Contains(err.Error(), "INVALID QID") {
		return nil, err
	}

	dir_user := GetField(mPath, "dir_user")
	path_quiz := GetField(mPath, "path_quiz")
	count := GetField(obj, "count", "100")
	FETCH_ROOT := filepath.Join("/", "var", "www", "qdp_users")
	switch runtime.GOOS {
	case "windows":
		FETCH_ROOT = "./temp_out"
	}
	if err := EnsureDir(FETCH_ROOT); err != nil {
		return nil, err
	}
	opath_quiz := filepath.Join(user, "quiz_gen", quiz+".tsv")
	opath_quiz_abs := filepath.Join(FETCH_ROOT, opath_quiz)
	if err := EnsureFile(opath_quiz_abs); err != nil {
		return nil, err
	}
	DIR_REC := filepath.Join(dir_user, "answer_record", quiz)
	if err := EnsureDir(DIR_REC); err != nil {
		return nil, err
	}
	rec_correct := filepath.Join(DIR_REC, "correct.tsv")
	if err := EnsureFile(rec_correct); err != nil {
		return nil, err
	}
	rec_incorrect := filepath.Join(DIR_REC, "incorrect.tsv")
	if err := EnsureFile(rec_incorrect); err != nil {
		return nil, err
	}
	rec_blank := filepath.Join(DIR_REC, "blank.tsv")
	if err := EnsureFile(rec_blank); err != nil {
		return nil, err
	}
	DIR_RAT := filepath.Join(dir_user, "rating")
	if err := EnsureDir(DIR_RAT); err != nil {
		return nil, err
	}
	rating := filepath.Join(DIR_RAT, quiz+".tsv")
	if err := EnsureFile(rating); err != nil {
		return nil, err
	}

	//////////////////////////////////////////

	now := time.Now()

	// 强制添加的：做错的，未做完的，标星主观题到期的
	ids_inc_incorrect, err := ColumnList(rec_incorrect, 1)
	if err != nil {
		return nil, err
	}
	ids_inc_blank, err := ColumnList(rec_blank, 1)
	if err != nil {
		return nil, err
	}
	ids_inc_rated, err := OverdueRatedIDs(rating, now)
	if err != nil {
		return nil, err
	}

	// 添加剩下范围内要剔除的：作对的，所有标星主观题
	ids_exc_correct, err := ColumnList(rec_correct, 1)
	if err != nil {
		return nil, err
	}
	ids_exc_rated, err := ColumnList(rating, 1)
	if err != nil {
		return nil, err
	}

	ids_inc := MergeSlices(ids_inc_incorrect, ids_inc_rated, ids_inc_blank)
	ids_exc := MergeSlices(ids_exc_correct, ids_exc_rated) // 标星的主观题除非上面加入，否则一律屏蔽

	// ID 一致性检查
	ids_quiz, err := ColumnList(path_quiz, 1)
	if err != nil {
		return nil, err
	}
	if len(Difference(ids_inc, ids_quiz)) > 0 || len(Difference(ids_exc, ids_quiz)) > 0 {
		eid_in := fmt.Sprintf("\nNOT in Quiz BUT in REC_INCORRECT: %v", Difference(ids_inc_incorrect, ids_quiz))
		eid_bl := fmt.Sprintf("\nNOT in Quiz BUT in REC_BLANK: %v", Difference(ids_inc_blank, ids_quiz))
		eid_co := fmt.Sprintf("\nNOT in Quiz BUT in REC_CORRECT: %v", Difference(ids_exc_correct, ids_quiz))
		eid_ra := fmt.Sprintf("\nNOT in Quiz BUT in REC_RATING: %v", Difference(ids_exc_rated, ids_quiz))
		return nil, fmt.Errorf("Rec-IDs or Rating-IDs are NOT consistent to Quiz-IDs: %s %s %s %s", eid_in, eid_bl, eid_co, eid_ra)
	}

	nGen := 0
	if nGen, err = QuizGen(path_quiz, opath_quiz_abs, AtoI0(count), ids_inc, ids_exc); err != nil {
		return nil, err
	}
	if _, err = GroupSortTSV(opath_quiz_abs, 3, 4, true); err != nil {
		return nil, err
	}

	maps.Copy(obj, M{
		"status": "success",
		"time":   now.Format("2006-01-02 15:04:05"),
		"path":   "/" + opath_quiz,
		"info":   fmt.Sprintf("%d questions are generated", nGen),
	})
	return ToJSON(obj), nil
}
