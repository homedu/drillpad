package utils

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type M map[string]any

func ToJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func EqualIgnoreOrder[S ~[]E, E cmp.Ordered](a, b S) bool {
	if len(a) != len(b) {
		return false
	}
	// 拷贝一份，避免修改原切片的顺序
	aCopy := slices.Clone(a)
	bCopy := slices.Clone(b)
	slices.Sort(aCopy)
	slices.Sort(bCopy)
	return slices.Equal(aCopy, bCopy)
}

func AnysToStrings(input []any) ([]string, error) {
	res := make([]string, 0, len(input))
	for i, v := range input {
		s, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("第 %d 个元素不是 string 类型: %T", i, v)
		}
		res = append(res, s)
	}
	return res, nil
}

func AnysToStringsForce(input []any) []string {
	res := make([]string, 0, len(input))
	for _, v := range input {
		res = append(res, fmt.Sprint(v))
	}
	return res
}

// Difference 返回在 a 中但不在 b 中的元素（差集 A - B）
func Difference[S ~[]E, E comparable](a, b S) S {
	// 用空结构体 struct{} 节省内存
	bSet := make(map[E]struct{}, len(b))
	for _, v := range b {
		bSet[v] = struct{}{}
	}
	var diff S
	for _, v := range a {
		if _, found := bSet[v]; !found {
			diff = append(diff, v)
		}
	}
	return diff
}

func GetField(obj map[string]any, key string) string {
	switch v := obj[key].(type) {
	case nil:
		return ""
	case bool:
		if !v {
			return ""
		}
		return "true"
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	default:
		b, _ := json.Marshal(v)
		return string(b)
	}
}

func SafeSegment(s string) bool {
	return s != "" && s != "." && s != ".." && !strings.ContainsAny(s, `/\`)
}

func EnsureFile(filePath string) error {
	// 1. 基础合法性校验：不能为空、不能含空字节、不能以 "/" 结尾（目录特征）
	if strings.TrimSpace(filePath) == "" ||
		strings.ContainsRune(filePath, '\x00') ||
		strings.HasSuffix(filePath, "/") {
		return fmt.Errorf("invalid file path: %q", filePath)
	}

	// 2. 清理路径并排除 "."、".." 等纯目录指向
	cleaned := filepath.Clean(filePath)
	if cleaned == "." || cleaned == ".." || strings.HasSuffix(cleaned, "/..") {
		return fmt.Errorf("invalid file path: %q", filePath)
	}

	// 3. 检查目标是否存在
	info, err := os.Stat(cleaned)
	if err == nil {
		if info.IsDir() {
			return fmt.Errorf("path %q already exists as a directory", filePath)
		}
		return nil // 文件已存在，什么也不做
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err // 权限不足等其他系统错误
	}

	// 4. 确保父目录存在并创建空文件
	if err := os.MkdirAll(filepath.Dir(cleaned), 0755); err != nil {
		return err
	}

	f, err := os.OpenFile(cleaned, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	return f.Close()
}
