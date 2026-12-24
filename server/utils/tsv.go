package utils

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
)

// DeleteRowsByCell 就地修改无头 TSV:
// 第 col 列(从 1 开始)的值恰好等于 values 中[任意一个!!!]的行被删除,其余非空行保留。
// 返回真正因匹配而被删除的行数。
//   - values 至少提供一个,否则返回错误
//   - 空行既不计数,也不写入输出
//   - 该列不存在的短行视为不匹配,予以保留
func DeleteRowsByValuesTSV(path string, col int, first any, rest ...any) (int, error) {
	if col < 1 {
		return 0, fmt.Errorf("列序号必须 >= 1 (col=%d)", col)
	}
	if !strings.HasSuffix(path, ".tsv") {
		return 0, fmt.Errorf("传入不是TSV文件")
	}

	// 转成 [][]byte,避免每行重复转换
	targets := make([][]byte, 0, 1+len(rest))
	targets = append(targets, fmt.Append(nil, first))
	for _, v := range rest {
		targets = append(targets, fmt.Append(nil, v))
	}

	in, err := os.Open(path)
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

	tmp, err := os.CreateTemp(filepath.Dir(path), ".delrows-*.tmp")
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
		return 0, fmt.Errorf("读取 %s 失败: %w", path, err)
	}
	if err := w.Flush(); err != nil {
		tmp.Close()
		return 0, err
	}
	if err := tmp.Close(); err != nil {
		return 0, err
	}
	closeIn()

	if st, err := os.Stat(path); err == nil {
		_ = os.Chmod(tmpName, st.Mode())
	}
	if err := os.Rename(tmpName, path); err != nil {
		return 0, err
	}
	return deleted, nil
}

// GroupSortTSV 调用 Miller (mlr) 处理无表头 TSV:
//   - 按 groupCol 列的内容分组(同组记录相邻)
//   - 组内按 sortCol 列的数值升序排序
//
// path: TSV 文件路径(无表头)
// groupCol: 分组列序号,从 1 开始
// sortCol:  组内排序依据列序号,从 1 开始
// inPlace:  true  -> 就地修改原文件(mlr -I),返回的 rows 为 nil
// false -> 不改动原文件,返回排序后的行
func GroupSortTSV(path string, groupCol, sortCol int, inPlace bool) ([][]string, error) {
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
		path,
	)

	cmd := exec.Command("mlr", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("mlr 执行失败: %w, stderr: %s", err, strings.TrimSpace(stderr.String()))
	}
	if err := os.Chmod(path, 0644); err != nil {
		return nil, err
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

func ExistsInTSV(path string, col int, value any) bool {
	values, err := ColumnList(path, col)
	if err != nil {
		return false
	}
	return slices.Contains(values, fmt.Sprint(value))
}

// UpsertTSV 按键列更新或插入一行，更新时只改动传入的列（合并语义）。
//
//   - col:    键所在的列，从 1 开始；键值为 fields[col-1]，不能为 nil。
//   - fields: 第 i 个元素对应第 i 列：
//     nil          → 保留该列原值（新增行时为空串）；
//     ""（空串）   → 把该列清空；
//     其他值       → 用 fmt.Sprint 转成字符串并写入该列；
//     fields 之外的列（比 fields 更靠后的列）一律保留原值。
//
// 若文件中已有某行第 col 列等于键值，则只更新该行（第一个匹配行）；
// 否则把 fields 作为新行追加到末尾（nil 的位置补空串）。
// 文件不存在时会新建。
//
// 返回被更新或新增的那一行的行号（从 1 开始）。
func UpsertTSV(path string, col int, fields ...any) (int, error) {
	if col < 1 || col > len(fields) {
		return 0, fmt.Errorf("col %d out of range [1, %d]", col, len(fields))
	}
	if fields[col-1] == nil {
		return 0, fmt.Errorf("key field (col %d) must not be nil", col)
	}

	// 转成字符串；isSet[i] 表示该位置是否需要写入
	strs := make([]string, len(fields))
	isSet := make([]bool, len(fields))
	for i, f := range fields {
		if f == nil {
			continue
		}
		s := fmt.Sprint(f)
		if strings.ContainsAny(s, "\t\r\n") {
			return 0, fmt.Errorf("field %d contains tab or newline: %q", i+1, s)
		}
		strs[i] = s
		isSet[i] = true
	}
	key := strs[col-1]

	// 读取原文件所有行
	var lines []string
	f, err := os.Open(path)
	switch {
	case err == nil:
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)
		for sc.Scan() {
			lines = append(lines, sc.Text())
		}
		scErr := sc.Err()
		f.Close()
		if scErr != nil {
			return 0, fmt.Errorf("read %s: %w", path, scErr)
		}
	case errors.Is(err, fs.ErrNotExist):
		// 视为空文件
	default:
		return 0, fmt.Errorf("open %s: %w", path, err)
	}

	// 查找已存在的行并合并
	lineNo := 0
	for i, line := range lines {
		cols := strings.Split(line, "\t")
		if len(cols) < col || cols[col-1] != key {
			continue
		}
		for j := range strs {
			if !isSet[j] {
				continue // nil：保留原值
			}
			for len(cols) <= j { // 原行列数不足时补空列
				cols = append(cols, "")
			}
			cols[j] = strs[j]
		}
		lines[i] = strings.Join(cols, "\t")
		lineNo = i + 1
		break
	}

	// 没找到：追加新行（nil 的位置为空串）
	if lineNo == 0 {
		lines = append(lines, strings.Join(strs, "\t"))
		lineNo = len(lines)
	}

	// 写临时文件后原子替换
	mode := fs.FileMode(0o644)
	if st, err := os.Stat(path); err == nil {
		mode = st.Mode().Perm()
	}
	tmpPath := path + ".tmp"
	out, err := os.OpenFile(tmpPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if err != nil {
		return 0, fmt.Errorf("create tmp file: %w", err)
	}
	w := bufio.NewWriter(out)
	for _, line := range lines {
		if _, err = w.WriteString(line + "\n"); err != nil {
			break
		}
	}
	if err == nil {
		err = w.Flush()
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmpPath)
		return 0, fmt.Errorf("write tmp file: %w", err)
	}
	if err = os.Rename(tmpPath, path); err != nil {
		os.Remove(tmpPath)
		return 0, fmt.Errorf("rename tmp file: %w", err)
	}
	return lineNo, nil
}

// WriteTSV 将 fields 作为一行写入 TSV 文件（upsert）。
//
//   - col:    键所在的列，从 1 开始；键值为 fields[col-1]。
//   - fields: 整行的各列，用 fmt.Sprint 转成字符串，以 \t 连接。
//
// 若文件中已有某行的第 col 列等于键值，则[整行]替换!（只替换第一个匹配行）；
// 否则追加到文件末尾。文件不存在时会新建。
//
// 返回被替换或新增的那一行的行号（从 1 开始）。
func WriteTSV(path string, col int, fields ...any) (int, error) {
	if col < 1 || col > len(fields) {
		return 0, fmt.Errorf("col %d out of range [1, %d]", col, len(fields))
	}

	// 转成字符串并校验（含 \t / \n / \r 会破坏 TSV 结构）
	strs := make([]string, len(fields))
	for i, f := range fields {
		s := fmt.Sprint(f)
		if strings.ContainsAny(s, "\t\r\n") {
			return 0, fmt.Errorf("field %d contains tab or newline: %q", i+1, s)
		}
		strs[i] = s
	}
	key := strs[col-1]
	newLine := strings.Join(strs, "\t")

	// 读取原文件所有行
	var lines []string
	f, err := os.Open(path)
	switch {
	case err == nil:
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)
		for sc.Scan() {
			lines = append(lines, sc.Text())
		}
		scErr := sc.Err()
		f.Close()
		if scErr != nil {
			return 0, fmt.Errorf("read %s: %w", path, scErr)
		}
	case errors.Is(err, fs.ErrNotExist):
		// 视为空文件
	default:
		return 0, fmt.Errorf("open %s: %w", path, err)
	}

	// 查找已存在的行
	lineNo := 0
	for i, line := range lines {
		cols := strings.Split(line, "\t")
		if len(cols) >= col && cols[col-1] == key {
			lines[i] = newLine
			lineNo = i + 1
			break
		}
	}
	if lineNo == 0 {
		lines = append(lines, newLine)
		lineNo = len(lines)
	}

	// 写临时文件后原子替换
	mode := fs.FileMode(0o644)
	if st, err := os.Stat(path); err == nil {
		mode = st.Mode().Perm()
	}
	tmpPath := path + ".tmp"
	out, err := os.OpenFile(tmpPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if err != nil {
		return 0, fmt.Errorf("create tmp file: %w", err)
	}
	w := bufio.NewWriter(out)
	for _, line := range lines {
		if _, err = w.WriteString(line + "\n"); err != nil {
			break
		}
	}
	if err == nil {
		err = w.Flush()
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmpPath)
		return 0, fmt.Errorf("write tmp file: %w", err)
	}
	if err = os.Rename(tmpPath, path); err != nil {
		os.Remove(tmpPath)
		return 0, fmt.Errorf("rename tmp file: %w", err)
	}
	return lineNo, nil
}

// LoadMapFromTSV 从 TSV 文件中取出两列，构成 map[key]value。
//
//   - path:   TSV 文件路径
//   - colKey: 作为 key 的列号（从 1 开始）
//   - colVal: 作为 value 的列号（从 1 开始）
//
// 规则：
//   - 重复的 key，后面的行覆盖前面的；
//   - 空行、以及列数不足 max(colKey, colVal) 的行会被跳过；
//   - value 按 T 的类型从字符串转换，支持 string、各种 int/uint/float、bool，
//     以及 time.Duration（用 time.ParseDuration 解析）；
//   - 转换失败时返回带行号的错误。
func LoadMapFromTSV[T any](path string, colKey, colVal int) (map[string]T, error) {
	if colKey < 1 || colVal < 1 {
		return nil, fmt.Errorf("column numbers must be >= 1 (got key=%d, val=%d)", colKey, colVal)
	}
	need := max(colKey, colVal)

	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	m := make(map[string]T)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)

	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSuffix(sc.Text(), "\r")
		if line == "" {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) < need {
			continue
		}
		v, err := parseValue[T](cols[colVal-1])
		if err != nil {
			return nil, fmt.Errorf("%s:%d: column %d: %w", path, lineNo, colVal, err)
		}
		m[cols[colKey-1]] = v // 后面的覆盖前面的
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return m, nil
}

// parseValue 把字符串转换为 T。
func parseValue[T any](s string) (T, error) {
	var zero T
	rv := reflect.New(reflect.TypeOf(&zero).Elem()).Elem()

	// time.Duration 的底层是 int64，需要特殊处理
	if rv.Type() == reflect.TypeOf(time.Duration(0)) {
		d, err := time.ParseDuration(s)
		if err != nil {
			return zero, err
		}
		rv.SetInt(int64(d))
		return rv.Interface().(T), nil
	}

	switch rv.Kind() {
	case reflect.String:
		rv.SetString(s)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(s, 10, rv.Type().Bits())
		if err != nil {
			return zero, err
		}
		rv.SetInt(n)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, err := strconv.ParseUint(s, 10, rv.Type().Bits())
		if err != nil {
			return zero, err
		}
		rv.SetUint(n)
	case reflect.Float32, reflect.Float64:
		n, err := strconv.ParseFloat(s, rv.Type().Bits())
		if err != nil {
			return zero, err
		}
		rv.SetFloat(n)
	case reflect.Bool:
		b, err := strconv.ParseBool(s)
		if err != nil {
			return zero, err
		}
		rv.SetBool(b)
	default:
		return zero, fmt.Errorf("unsupported value type %s", rv.Type())
	}
	return rv.Interface().(T), nil
}

// ScanTSV 逐行扫描 TSV 文件，对每一行调用 fn(row, m)。
//
//   - row: 行号，从 1 开始
//   - m:   该行的列映射，key 为列号（从 1 开始），value 为该列的字符串（类型 any）
//
// 如果 fn 修改了 m 中某个 key 的值（fmt.Sprint 后与原值不同），修改会写回原文件：
//   - 修改已有列：替换该列的值；
//   - 新增一个超出当前列数的 key：中间缺的列补空串；
//   - 从 m 中 delete 某个 key：视为不修改，保留原值。
//
// 没有任何修改时不会改动原文件。出错时错误通过 log 输出；
func ScanTSV(path string, fn func(row int, m map[int]any) bool) (err error) {
	in, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer in.Close()

	mode := fs.FileMode(0o644)
	if st, e := in.Stat(); e == nil {
		mode = st.Mode().Perm()
	}

	tmpPath := path + ".tmp"
	out, err := os.OpenFile(tmpPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if err != nil {
		return fmt.Errorf("create tmp file: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			out.Close()
			os.Remove(tmpPath)
		}
	}()

	w := bufio.NewWriter(out)
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)

	changed := false
	row := 0
	for sc.Scan() {
		row++
		line := sc.Text()
		cols := strings.Split(line, "\t")

		m := make(map[int]any, len(cols))
		for i, c := range cols {
			m[i+1] = c
		}

		if !fn(row, m) {
			// 返回 false：删除该行，不写入临时文件
			changed = true
			continue
		}

		// 把 m 的修改应用到 cols
		lineChanged := false
		for k, v := range m {
			if k < 1 {
				return fmt.Errorf("row %d: invalid column key %d", row, k)
			}
			s := fmt.Sprint(v)
			if strings.ContainsAny(s, "\t\r\n") {
				return fmt.Errorf("row %d col %d: value contains tab or newline: %q", row, k, s)
			}
			if k <= len(cols) {
				if cols[k-1] != s {
					cols[k-1] = s
					lineChanged = true
				}
			} else {
				// 新增列：补齐中间的空列
				for len(cols) < k {
					cols = append(cols, "")
				}
				cols[k-1] = s
				lineChanged = true
			}
		}

		if lineChanged {
			changed = true
			line = strings.Join(cols, "\t")
		}
		if _, err := w.WriteString(line + "\n"); err != nil {
			return fmt.Errorf("write tmp file: %w", err)
		}
	}
	if err := sc.Err(); err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}

	if !changed {
		return nil // 没有修改，保持原文件不动（defer 会清理临时文件）
	}

	if err := w.Flush(); err != nil {
		return fmt.Errorf("write tmp file: %w", err)
	}
	if err := out.Close(); err != nil {
		return fmt.Errorf("close tmp file: %w", err)
	}
	// 重命名前必须先关闭输入文件，否则在 Windows 上无法替换仍被打开的文件
	in.Close()
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("rename tmp file: %w", err)
	}
	committed = true
	return nil
}
