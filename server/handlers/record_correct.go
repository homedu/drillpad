package handlers

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"sort"
	"time"

	. "github.com/homedu/quiz-drill-pad/server/utils"
)

var mEBHS = map[int]int{
	0:    1,
	1:    2,
	2:    4,
	4:    7,
	7:    15,
	15:   30,
	30:   60,
	60:   120,
	120:  240,
	240:  365,
	365:  730,
	730:  1460,
	1460: 2920,
	2920: 5840,
	5840: math.MaxInt16,
}

var keys = slices.Collect(maps.Keys(mEBHS))

func overdueDays(deadline time.Time) int {
	elapsed := time.Since(deadline)
	if elapsed <= 0 {
		return 0 // 未逾期
	}
	// 向下取整：满 24 小时算 1 天（不足 24 小时为 0）
	return int(elapsed / (24 * time.Hour))
}

func getValidPeriod[T time.Time | string](deadline T, period int) (int, error) {
	dl, err := time.Parse(time.DateTime, fmt.Sprint(deadline))
	if err != nil {
		return -1, err
	}

	pos, _ := slices.BinarySearch(keys, period)
	k_start := keys[0]

	switch nOverdue := overdueDays(dl); {

	case nOverdue < 2:
		if d, ok := mEBHS[period]; ok {
			return d, nil
		}
		return mEBHS[keys[pos-1]], nil

	case nOverdue >= 2 && nOverdue < 4:
		if d, ok := mEBHS[pos-1]; ok {
			return d, nil
		}
		return mEBHS[k_start], nil

	case nOverdue >= 4 && nOverdue < 7:
		if d, ok := mEBHS[pos-2]; ok {
			return d, nil
		}
		return mEBHS[k_start], nil

	case nOverdue >= 7 && nOverdue < 15:
		if d, ok := mEBHS[pos-3]; ok {
			return d, nil
		}
		return mEBHS[k_start], nil

	case nOverdue >= 15 && nOverdue < 30:
		if d, ok := mEBHS[pos-4]; ok {
			return d, nil
		}
		return mEBHS[k_start], nil

	case nOverdue >= 30:
		return mEBHS[k_start], nil
	}

	return mEBHS[k_start], nil
}

func init() {
	sort.Ints(keys)
}

func RecCorrect(rec_correct, rec_incorrect, rec_blank string, idsCorrect ...string) {

	// STEP 1. delete any correct qid from blank.tsv
	DeleteRowsByValuesTSV(rec_blank, 1, "", StrsToAnys(idsCorrect)...)

	// STEP 2. 根据答对的题目，调整 incorrect.tsv 的再重复次数
	// 还在 incorrect.tsv 保留的错题ID，不参与记录到 correct.tsv
	for _, qid_c := range idsCorrect {
		// m[1]: qid
		// m[2]: submit_time
		// m[3]: repeat_times
		ScanTSV(rec_incorrect, func(row int, m map[int]any) bool {
			if m[1] == qid_c && m[3] != nil {
				times := AtoI0(m[3].(string))
				m[2] = NowS()
				m[3] = times - 1
				return m[3].(int) > 0
			}
			return true
		})
	}

	ids_incorrect_all := FetchIncorrect(rec_incorrect)
	ids_correct_in := Difference(idsCorrect, ids_incorrect_all)

	// STEP 3. 完全没有被记录错题的QID，才变更对应的 correct.tsv 艾宾浩斯数值
	for _, qid := range ids_correct_in {
		// STEP 3-1. 先记录所有作对的ID
		UpsertTSV(rec_correct, 1, qid, NowS())
		// STEP 3-2. 再根据艾宾浩斯调整“掌握”有效期及再次出现的时间
		ScanTSV(rec_correct, func(row int, m map[int]any) bool {
			// m[1]: qid
			// m[2]: submit_time
			// m[3]: valid_period(days)
			// m[4]: expire_time
			if m[1] == qid && m[2] != nil {
				period := 0
				if m[3] == nil && m[4] == nil {
					period = mEBHS[keys[0]]
				} else if m[3] != nil && m[4] != nil {
					period, _ = getValidPeriod(m[4].(string), AtoI0(m[3].(string)))
				}
				m[2] = NowS()
				m[3] = fmt.Sprintf("%d", period)
				m[4] = Now().Add(24 * time.Hour * time.Duration(period)).Format("2006-01-02 15:04:05")
			}
			return true
		})
	}
}

func FetchCorrect(rec_correct string) []string {
	expired := []string{}
	ScanTSV(rec_correct, func(row int, m map[int]any) bool {
		exp, _ := time.Parse(time.DateTime, m[4].(string))
		if Now().Sub(exp) > 1*time.Second { // 过期了，需要重新练习
			expired = append(expired, m[1].(string))
		}
		return true
	})
	return expired
}
