package utils

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
	"uuid"

	"github.com/smallnest/seq"
)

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

// EnsureDir 验证路径合法性（Linux 平台）；若目录已存在则什么也不做，不存在则递归创建该目录。
func EnsureDir(dirPath string) error {
	// 1. 基础合法性校验：不能为空、不能含空字节
	// 注意：与 EnsureFile 不同，目录路径允许以 "/" 结尾（如 "./logs/" 或 "/tmp/data/"）
	if strings.TrimSpace(dirPath) == "" || strings.ContainsRune(dirPath, '\x00') {
		return fmt.Errorf("invalid directory path: %q", dirPath)
	}

	// 2. 清理路径（会自动去掉末尾多余的 "/"，如 "./logs/" -> "logs"，根目录 "/" 保持 "/"）
	cleaned := filepath.Clean(dirPath)

	// 3. 检查目标路径当前状态
	info, err := os.Stat(cleaned)
	if err == nil {
		// 路径已存在：如果是普通文件而非目录，必须报错；如果已是目录，什么也不做
		if !info.IsDir() {
			return fmt.Errorf("path %q already exists as a file, not a directory", dirPath)
		}
		return nil
	}

	// 如果发生非“路径不存在”的其他系统错误（如权限不足、路径中间某段已是普通文件等）
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	// 4. 目录不存在，递归创建（包括所有缺失的父目录）
	return os.MkdirAll(cleaned, 0755)
}

// RequireFile 验证路径合法性（Linux 平台）；要求目标必须是已存在的文件，否则报错。
func RequireFile(filePath string) error {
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

	// 3. 检查目标是否存在（不存在或有权限等系统错误时直接返回错误）
	info, err := os.Stat(cleaned)
	if err != nil {
		return err
	}

	// 4. 必须为文件，不能是目录
	if info.IsDir() {
		return fmt.Errorf("path %q exists, but it is a directory, not a file", filePath)
	}

	return nil
}

// RequireDir 验证路径合法性（Linux 平台）；要求目标必须是已存在的目录，否则报错。
func RequireDir(dirPath string) error {
	// 1. 基础合法性校验：不能为空、不能含空字节
	if strings.TrimSpace(dirPath) == "" || strings.ContainsRune(dirPath, '\x00') {
		return fmt.Errorf("invalid directory path: %q", dirPath)
	}

	// 2. 清理路径
	cleaned := filepath.Clean(dirPath)

	// 3. 检查目标是否存在（不存在或有权限等系统错误时直接返回错误）
	info, err := os.Stat(cleaned)
	if err != nil {
		return err
	}

	// 4. 必须为目录，不能是普通文件
	if !info.IsDir() {
		return fmt.Errorf("path %q exists, but it is a file, not a directory", dirPath)
	}

	return nil
}

// ListDeepFiles 深度遍历 dir，返回其下所有符合扩展名条件的文件的相对路径（相对于 dir）。
//
// 参数：
//   - dir:      要遍历的根目录
//   - trimExts: 为 true 时，返回的路径去掉文件扩展名
//   - exts:     扩展名集合（如 ".go"、"go"、".GO" 均可，不区分大小写）；
//     不提供则返回所有文件
func ListDeepFiles(dir string, trimExts bool, exts ...string) ([]string, error) {
	// 规范化扩展名集合：统一小写并确保以 "." 开头
	extSet := make(map[string]struct{}, len(exts))
	for _, e := range exts {
		e = strings.ToLower(strings.TrimSpace(e))
		if e == "" {
			continue
		}
		if !strings.HasPrefix(e, ".") {
			e = "." + e
		}
		extSet[e] = struct{}{}
	}

	var files []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// 只处理文件，跳过目录
		if d.IsDir() {
			return nil
		}
		ext := filepath.Ext(path)
		// 如果指定了扩展名，则进行过滤
		if len(extSet) > 0 {
			if _, ok := extSet[strings.ToLower(ext)]; !ok {
				return nil
			}
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		if trimExts {
			rel = strings.TrimSuffix(rel, ext)
		}
		if rel != "" {
			files = append(files, rel)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}

func ListDeepFileNames(dir string, trimExts bool, exts ...string) ([]string, error) {
	list, err := ListDeepFiles(dir, trimExts, exts...)
	if err != nil {
		return nil, err
	}
	return seq.From(list).Map(func(s string) string {
		_, f := filepath.Split(s)
		return f
	}).Collect(), nil
}

// ListSubDirs 返回 dir 下的一级子目录名,按字节序排序
func ListSubDirs(dir string) ([]string, error) {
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

// ListSubFiles 返回 dir 下一级的文件名(不含子目录,不递归),按字节序排序。
// exts 为可选的扩展名过滤,可传多个,例如 ".tsv", "txt";
// 不提供时返回全部文件。扩展名匹配不区分大小写,前导的点可写可不写。
func ListSubFiles(dir string, trimExts bool, exts ...string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	// 规范化扩展名:统一为小写并带前导点,空串忽略
	extSet := make(map[string]struct{}, len(exts))
	for _, ext := range exts {
		ext = strings.ToLower(strings.TrimSpace(ext))
		if ext == "" {
			continue
		}
		if !strings.HasPrefix(ext, ".") {
			ext = "." + ext
		}
		extSet[ext] = struct{}{}
	}

	var names []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		// 排除符号链接指向目录的情况
		if e.Type()&os.ModeSymlink != 0 {
			if fi, err := os.Stat(filepath.Join(dir, e.Name())); err != nil || fi.IsDir() {
				continue
			}
		}
		if len(extSet) > 0 {
			if _, ok := extSet[strings.ToLower(filepath.Ext(e.Name()))]; !ok {
				continue
			}
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)

	// 返回前统一处理:按需去掉扩展名
	if trimExts {
		for i, n := range names {
			names[i] = strings.TrimSuffix(n, filepath.Ext(n))
		}
	}

	return names, nil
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

// GroupSortTSV 调用 Miller (mlr) 处理无表头 TSV:
//   - 按 groupCol 列的内容分组(同组记录相邻)
//   - 组内按 sortCol 列的数值升序排序
//
// filePath: TSV 文件路径(无表头)
// groupCol: 分组列序号,从 1 开始
// sortCol:  组内排序依据列序号,从 1 开始
// inPlace:  true  -> 就地修改原文件(mlr -I),返回的 rows 为 nil
// false -> 不改动原文件,返回排序后的行
func GroupSortTSV(filePath string, groupCol, sortCol int, inPlace bool) ([][]string, error) {
	if groupCol < 1 || sortCol < 1 {
		return nil, fmt.Errorf("列序号必须 >= 1 (groupCol=%d, sortCol=%d)", groupCol, sortCol)
	}
	if _, err := exec.LookPath("mlr"); err != nil {
		return nil, fmt.Errorf("未找到 mlr,请先安装 Miller: %w", err)
	}

	args := make([]string, 0, 10)
	if inPlace {
		args = append(args, "-I") // 主选项,必须放在动词(sort)之前
	}
	args = append(args,
		"--tsv",
		"--implicit-tsv-header",
		"--allow-ragged-csv-input", // 允许各行列数不一致
		"--headerless-tsv-output",
		"sort",
		"-f", strconv.Itoa(groupCol),
		"-nf", strconv.Itoa(sortCol),
		filePath,
	)

	cmd := exec.Command("mlr", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("mlr 执行失败: %w, stderr: %s", err, strings.TrimSpace(stderr.String()))
	}

	// 就地模式:结果已写回原文件,stdout 为空
	if inPlace {
		return nil, nil
	}

	out := strings.TrimRight(stdout.String(), "\r\n")
	if out == "" {
		return nil, nil
	}

	lines := strings.Split(out, "\n")
	rows := make([][]string, 0, len(lines))
	for _, line := range lines {
		rows = append(rows, strings.Split(strings.TrimRight(line, "\r"), "\t"))
	}
	return rows, nil
}

// ColumnsTSV 读取 TSV 文件,按 cols 指定的列(从 1 开始)取值。
// 返回值与 cols 一一对应:result[k] 是第 cols[k] 列在每一行中的值。
//   - 列序号 < 1,或所有行都没有该列:result[k] 为 nil
//   - 该列存在:result[k] 长度等于文件行数;
//     该行有此列但内容为空,或该行比较短(缺此列),对应元素都是 ""
//
// 未提供 cols 时默认取第 1 列。文件无法打开时返回 nil。
func ColumnsTSV(path string, cols ...int) ([][]*string, error) {
	if len(cols) == 0 {
		cols = []int{1}
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	result := make([][]*string, len(cols))
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		fields := strings.Split(sc.Text(), "\t")
		for k, c := range cols {
			var p *string
			if c >= 1 && c <= len(fields) {
				v := fields[c-1]
				p = &v
			}
			result[k] = append(result[k], p)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("读取 %s 失败: %w", path, err)
	}
	return result, nil
}

func ColumnList(path string, col int) ([]string, error) {
	ml, err := ColumnsTSV(path, col)
	if err != nil {
		return nil, err
	}
	var rt = []string{}
	if len(ml) > 0 {
		list := ml[0]
		for _, cell := range list {
			if cell == nil {
				rt = append(rt, "*RAGGED*")
				continue
			}
			rt = append(rt, *cell)
		}
	}
	return rt, nil
}

func ColumnListDist(path string, col int) ([]string, error) {
	list, err := ColumnList(path, col)
	if err != nil {
		return nil, err
	}
	m := map[string]struct{}{}
	for _, elem := range list {
		m[elem] = struct{}{}
	}
	return slices.Collect(maps.Keys(m)), nil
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

// DeleteRowsByCell 就地修改无头 TSV:
// 第 col 列(从 1 开始)的值恰好等于 values 中任意一个的行被删除,其余非空行保留。
// 返回真正因匹配而被删除的行数。
//   - values 至少提供一个,否则返回错误
//   - 空行既不计数,也不写入输出
//   - 该列不存在的短行视为不匹配,予以保留
func DeleteRowsByValuesTSV(filePath string, col int, first string, rest ...string) (int, error) {
	if col < 1 {
		return 0, fmt.Errorf("列序号必须 >= 1 (col=%d)", col)
	}
	if !strings.HasSuffix(filePath, ".tsv") {
		return 0, fmt.Errorf("传入不是TSV文件")
	}

	// 转成 [][]byte,避免每行重复转换
	targets := make([][]byte, 0, 1+len(rest))
	targets = append(targets, []byte(first))
	for _, v := range rest {
		targets = append(targets, []byte(v))
	}

	in, err := os.Open(filePath)
	if err != nil {
		return 0, err
	}
	inClosed := false
	closeIn := func() {
		if !inClosed {
			in.Close()
			inClosed = true
		}
	}
	defer closeIn()

	tmp, err := os.CreateTemp(filepath.Dir(filePath), ".delrows-*.tmp")
	if err != nil {
		return 0, err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	deleted := 0
	w := bufio.NewWriterSize(tmp, 1<<20)
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 0, 1<<20), 64<<20)

	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		if valueInAny(line, col, targets) {
			deleted++
			continue
		}
		if _, err := w.Write(line); err != nil {
			tmp.Close()
			return 0, err
		}
		if err := w.WriteByte('\n'); err != nil {
			tmp.Close()
			return 0, err
		}
	}
	if err := sc.Err(); err != nil {
		tmp.Close()
		return 0, fmt.Errorf("读取 %s 失败: %w", filePath, err)
	}
	if err := w.Flush(); err != nil {
		tmp.Close()
		return 0, err
	}
	if err := tmp.Close(); err != nil {
		return 0, err
	}
	closeIn()

	if st, err := os.Stat(filePath); err == nil {
		_ = os.Chmod(tmpName, st.Mode())
	}
	if err := os.Rename(tmpName, filePath); err != nil {
		return 0, err
	}
	return deleted, nil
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
