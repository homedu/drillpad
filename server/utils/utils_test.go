package utils

import "testing"

func TestColumnList(t *testing.T) {
	col, _ := ColumnList("../../users/qmiao/quiz_bank/AZ-900.tsv", 26)
	t.Log(col)
}

func TestDeleteRowsByValueTSV(t *testing.T) {
	n, err := DeleteRowsByValuesTSV("../../users/qmiao/quiz_bank/AZ-900.tsv", 2, "MS")
	t.Log(n, err)
}
