package utils

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	"uuid"
)

func Now() time.Time {
	return time.Now()
}

func NowS() string {
	return time.Now().Format("2006-01-02 15:04:05")
}

// ContainsAll 判断 s 是否同时包含 substrs 中的【所有】子串
func ContainsAll(s string, substrs ...string) bool {
	for _, sub := range substrs {
		if !strings.Contains(s, sub) {
			return false
		}
	}
	return true
}

// ContainsAny 判断 s 是否包含 substrs 中的【任意一个】子串
func ContainsAny(s string, substrs ...string) bool {
	for _, sub := range substrs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

func FuncName(fn any) string {
	pc := reflect.ValueOf(fn).Pointer()
	if pc == 0 {
		return "<nil>"
	}
	fullName := runtime.FuncForPC(pc).Name() // 例如: "https://github.com"
	// 找到最后一个 '.' 的索引并截取后面部分
	if idx := strings.LastIndex(fullName, "."); idx != -1 {
		return fullName[idx+1:]
	}
	return fullName
}

type M map[string]any

// func ToJSON(v any) []byte {
// 	b, _ := json.Marshal(v)
// 	return b
// }

func ToJSON(v any) []byte {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
}

func IsUUID(s string) bool {
	_, err := uuid.Parse(s)
	return len(s) == 36 && err == nil
}

// AtoI0 对应 awk 的 `$5 + 0`:解析不了就当 0。
func AtoI0(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0
	}
	return n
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

func AnysToStrs(input []any) ([]string, error) {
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

func AnysToStrsForce(input []any) []string {
	res := make([]string, 0, len(input))
	for _, v := range input {
		res = append(res, fmt.Sprint(v))
	}
	return res
}

func StrsToAnys(input []string) []any {
	res := make([]any, 0, len(input))
	for _, v := range input {
		res = append(res, v)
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

// 可选的第三个参数 def:当取值结果为空串时,返回 def;未提供则返回空串(行为不变)。
//
// 用法:
//
//	GetField(obj, "user")            // 缺失 -> ""
//	GetField(obj, "user", "guest")   // 缺失/null/false/空串 -> "guest"
func GetField(obj M, key string, def ...string) string {
	val := ""
	switch v := obj[key].(type) {
	case nil:
		// 缺失或 null -> ""
	case bool:
		if v {
			val = "true"
		}
	case string:
		val = v
	case float64:
		val = strconv.FormatFloat(v, 'f', -1, 64)
	case []any:
		var ss []string
		for _, e := range v {
			b, _ := json.Marshal(e)
			ss = append(ss, strings.Trim(string(b), "\""))
		}
		val = strings.Join(ss, "\t")
	default:
		b, _ := json.Marshal(v)
		val = string(b)
	}
	if val == "" && len(def) > 0 {
		return def[0]
	}
	return val
}

func GetFieldAsArray[T any](obj M, key string, seps []string, def ...[]T) []T {
	fallback := func() []T {
		if len(def) > 0 && len(def[0]) > 0 {
			return def[0]
		}
		if len(def) > 0 {
			return def[0]
		}
		return []T{}
	}

	raw, ok := obj[key]
	if !ok || raw == nil {
		return fallback()
	}

	var res []T
	switch v := raw.(type) {
	case []T:
		res = v
	case []any:
		res = make([]T, 0, len(v))
		for _, item := range v {
			if converted, ok := convertTo[T](item); ok {
				res = append(res, converted)
			}
		}
	case string:
		parts := splitBySeps(v, seps)
		res = make([]T, 0, len(parts))
		for _, p := range parts {
			if converted, ok := convertTo[T](p); ok {
				res = append(res, converted)
			}
		}
	default:
		// 兼容其他具体类型的切片，如 []string, []int 等
		rv := reflect.ValueOf(raw)
		if rv.Kind() == reflect.Slice {
			res = make([]T, 0, rv.Len())
			for i := 0; i < rv.Len(); i++ {
				if converted, ok := convertTo[T](rv.Index(i).Interface()); ok {
					res = append(res, converted)
				}
			}
		}
	}

	if len(res) == 0 {
		return fallback()
	}
	return res
}

// 按 seps 中包含的任意字符切分字符串，并自动过滤空片段
func splitBySeps(s string, seps []string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	if len(seps) == 0 {
		return []string{s}
	}
	sepSet := strings.Join(seps, "")
	return strings.FieldsFunc(s, func(r rune) bool {
		return strings.ContainsRune(sepSet, r)
	})
}

// 通用类型转换（支持 string、数字、bool 及直接断言）
func convertTo[T any](val any) (T, bool) {
	var zero T
	if val == nil {
		return zero, false
	}
	if typed, ok := val.(T); ok {
		return typed, true
	}

	targetType := reflect.TypeOf(zero)
	if targetType == nil {
		// T 为 any 时直接返回
		return val.(T), true
	}

	strVal := strings.TrimSpace(fmt.Sprint(val))
	switch targetType.Kind() {
	case reflect.String:
		return any(strVal).(T), true
	case reflect.Int:
		if n, err := strconv.Atoi(strVal); err == nil {
			return any(n).(T), true
		}
	case reflect.Int64:
		if n, err := strconv.ParseInt(strVal, 10, 64); err == nil {
			return any(n).(T), true
		}
	case reflect.Float64:
		if f, err := strconv.ParseFloat(strVal, 64); err == nil {
			return any(f).(T), true
		}
	case reflect.Bool:
		if b, err := strconv.ParseBool(strVal); err == nil {
			return any(b).(T), true
		}
	}
	return zero, false
}

func SafeSegment(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	if s == "." || s == ".." {
		return false
	}
	if strings.HasPrefix(s, `/`) {
		return false
	}
	if strings.HasPrefix(s, ".") && strings.ContainsAny(s, `/\`) {
		return false
	}
	return true
}

// IsReadableScalar 判断 data 是否为人眼可读的标量文本:
// 合法 UTF-8、非空、无控制字符(允许 \t \r \n)、且不是 JSON 对象/数组。
func IsReadableScalar(data []byte) bool {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || !utf8.Valid(trimmed) {
		return false
	}
	// 以 { 或 [ 开头视为复合结构,不是 scalar。
	// 不再调用 json.Valid:这类文本即使不是严格合法 JSON,也不像"简单值"。
	if c := trimmed[0]; c == '{' || c == '[' {
		return false
	}
	for _, r := range string(trimmed) {
		if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
			return false
		}
	}
	return true
}

// MergeSlices 将若干个切片按顺序合并成一个新切片。
// 不修改入参,返回的是独立的新切片。
func MergeSlices[T any](slices ...[]T) []T {
	total := 0
	for _, s := range slices {
		total += len(s)
	}
	result := make([]T, 0, total) // 一次性分配,避免多次扩容
	for _, s := range slices {
		result = append(result, s...)
	}
	return result
}

// valueInAny 判断 line 的第 col 列是否等于 targets 中任意一个。
// 每行只定位一次该列,再逐个比较。列不存在返回 false。
func valueInAny(line []byte, col int, targets [][]byte) bool {
	i := 1
	for cell := range bytes.SplitSeq(line, []byte("\t")) {
		if i == col {
			for _, t := range targets {
				if bytes.Equal(cell, t) {
					return true
				}
			}
			return false
		}
		i++
	}
	return false
}
