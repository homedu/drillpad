package handlers

import (
	"slices"

	. "github.com/homedu/quiz-drill-pad/server/utils"
)

func RecBlank(rec_blank, rec_correct, rec_incorrect string, idsBlank ...string) {
	ids_cor_all, _ := ColumnList(rec_correct, 1)
	ids_inc_all, _ := ColumnList(rec_incorrect, 1)
	needRrc := []string{}
	for _, id_b := range idsBlank {
		if !slices.Contains(ids_cor_all, id_b) && !slices.Contains(ids_inc_all, id_b) {
			needRrc = append(needRrc, id_b)
		}
	}
	for _, r := range needRrc {
		UpsertTSV(rec_blank, 1, r, NowS())
	}
}

func FetchBlank(rec_blank string) []string {
	// 未答题题所有都要取出来做
	qids_b, _ := ColumnList(rec_blank, 1)
	return qids_b
}
