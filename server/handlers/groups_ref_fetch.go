package handlers

import (
	"context"
	"os"
	"path/filepath"

	. "github.com/homedu/quiz-drill-pad/server/utils"
	"github.com/nats-io/nats.go"
	"github.com/smallnest/seq"
)

func GroupsRefFetch(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	params, _, _, mPath, err := validateUserQuiz(msg.Data, true, true, false)
	if err != nil {
		return nil, err
	}

	group_list := GetFieldAsArray[string](params, "groups", []string{",", " ", "\n", "\t"})
	if len(group_list) == 0 {
		return ToJSON(M{
			"status":  "success",
			"content": []M{},
		}), nil
	}

	dir_group_ref := GetField(mPath, "dir_group_ref")
	ret := seq.From(group_list).Map(func(g string) M {
		group_ref_file := filepath.Join(dir_group_ref, g+".html")
		if content, err := os.ReadFile(group_ref_file); err == nil {
			return M{
				g: string(content),
			}
		}
		return nil
	}).Filter(func(m M) bool { return m != nil }).Collect()

	return ToJSON(M{
		"status":  "success",
		"content": ret,
	}), nil
}
