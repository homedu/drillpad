package handlers

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"sort"
	"strconv"

	"github.com/nats-io/nats.go"
)

// listSubDirs 返回 dir 下的一级子目录名,按字节序排序
func listSubDirs(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

func UserCheck(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	CHECK_USER := string(msg.Data)
	DIR_USERS := "../users"
	users, err := listSubDirs(DIR_USERS)
	if err != nil {
		return nil, err
	}
	if CHECK_USER == "*USER-LIST*" {
		data, err := json.Marshal(users)
		if err != nil {
			return nil, err
		}
		return []byte(data), nil
	}
	return []byte(strconv.FormatBool(slices.Contains(users, CHECK_USER))), nil
}
