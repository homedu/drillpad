package handlers

import (
	. "github.com/homedu/quiz-drill-pad/server/utils"
)

func RecIncorrect(rec_incorrect, rec_correct, rec_blank string, idsIncorrect ...string) {

	// STEP 1. delete any incorrect qid from blank.tsv
	DeleteRowsByValuesTSV(rec_blank, 1, "", StrsToAnys(idsIncorrect)...)

	// STEP 2. delete any incorrect qid from correct.tsv
	DeleteRowsByValuesTSV(rec_correct, 1, "", StrsToAnys(idsIncorrect)...)

	// STEP 3. 同步记录错的到 incorrect.tsv
	for _, qid_i := range idsIncorrect {
		// STEP 3-1. 先计入所有错题ID
		UpsertTSV(rec_incorrect, 1, qid_i, NowS())
		// STEP 3-2. 再确定重复次数
		ScanTSV(rec_incorrect, func(row int, m map[int]any) bool {
			// m[1]: qid
			// m[2]: submit_time
			// m[3]: repeat_times
			if m[1] == qid_i && m[2] != nil {
				times := 0
				if m[3] == nil {
					times = 3 // 第一回错，做三遍
				} else {
					times = AtoI0(m[3].(string)) + 2 // 错了还错，继续多做2遍
				}
				m[2] = NowS()
				m[3] = times
			}
			return true
		})
	}
}

func FetchIncorrect(rec_incorrect string) []string {
	// 错题所有都要取出来做
	qids_i, _ := ColumnList(rec_incorrect, 1)
	return qids_i
}
