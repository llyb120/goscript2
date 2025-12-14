package runtime

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// PackageRegistry 包注册表
type PackageRegistry struct {
	packages map[string]*Package
	mu       sync.RWMutex
}

// Package 表示一个包
type Package struct {
	Name      string
	Functions map[string]interface{}
	Types     map[string]reflect.Type
	Variables map[string]interface{}
	Constants map[string]interface{}
}

// NewPackageRegistry 创建包注册表
func NewPackageRegistry() *PackageRegistry {
	pr := &PackageRegistry{
		packages: make(map[string]*Package),
	}

	// 注册标准库包（部分）
	pr.registerStdPackages()

	return pr
}

// Register 注册包
func (pr *PackageRegistry) Register(name string, pkg *Package) {
	pr.mu.Lock()
	defer pr.mu.Unlock()
	pr.packages[name] = pkg
}

// Get 获取包
func (pr *PackageRegistry) Get(name string) (*Package, error) {
	pr.mu.RLock()
	defer pr.mu.RUnlock()

	pkg, ok := pr.packages[name]
	if !ok {
		return nil, fmt.Errorf("package not found: %s", name)
	}

	return pkg, nil
}

// registerStdPackages 注册标准库包
func (pr *PackageRegistry) registerStdPackages() {
	// fmt 包
	pr.Register("fmt", &Package{
		Name: "fmt",
		Functions: map[string]interface{}{
			"Print":    fmt.Print,
			"Println":  fmt.Println,
			"Printf":   fmt.Printf,
			"Sprint":   fmt.Sprint,
			"Sprintf":  fmt.Sprintf,
			"Sprintln": fmt.Sprintln,
			"Errorf":   fmt.Errorf,
			"Fprint":   fmt.Fprint,
			"Fprintln": fmt.Fprintln,
			"Fprintf":  fmt.Fprintf,
			"Sscan":    fmt.Sscan,
			"Sscanf":   fmt.Sscanf,
		},
	})

	// strings 包
	pr.Register("strings", &Package{
		Name: "strings",
		Functions: map[string]interface{}{
			"Contains":    strings.Contains,
			"ContainsAny": strings.ContainsAny,
			"Count":       strings.Count,
			"EqualFold":   strings.EqualFold,
			"Fields":      strings.Fields,
			"HasPrefix":   strings.HasPrefix,
			"HasSuffix":   strings.HasSuffix,
			"Index":       strings.Index,
			"IndexAny":    strings.IndexAny,
			"Join":        strings.Join,
			"LastIndex":   strings.LastIndex,
			"Repeat":      strings.Repeat,
			"Replace":     strings.Replace,
			"ReplaceAll":  strings.ReplaceAll,
			"Split":       strings.Split,
			"SplitN":      strings.SplitN,
			"ToLower":     strings.ToLower,
			"ToUpper":     strings.ToUpper,
			"Trim":        strings.Trim,
			"TrimLeft":    strings.TrimLeft,
			"TrimRight":   strings.TrimRight,
			"TrimSpace":   strings.TrimSpace,
			"TrimPrefix":  strings.TrimPrefix,
			"TrimSuffix":  strings.TrimSuffix,
		},
		Types: map[string]reflect.Type{
			"Builder":  reflect.TypeOf(strings.Builder{}),
			"Reader":   reflect.TypeOf(strings.Reader{}),
			"Replacer": reflect.TypeOf((*strings.Replacer)(nil)).Elem(),
		},
	})

	// strconv 包
	pr.Register("strconv", &Package{
		Name: "strconv",
		Functions: map[string]interface{}{
			"Atoi":       strconv.Atoi,
			"Itoa":       strconv.Itoa,
			"ParseBool":  strconv.ParseBool,
			"ParseFloat": strconv.ParseFloat,
			"ParseInt":   strconv.ParseInt,
			"ParseUint":  strconv.ParseUint,
			"FormatBool": strconv.FormatBool,
			"FormatInt":  strconv.FormatInt,
			"FormatUint": strconv.FormatUint,
			"Quote":      strconv.Quote,
			"Unquote":    strconv.Unquote,
		},
	})

	// math 包
	pr.Register("math", &Package{
		Name: "math",
		Functions: map[string]interface{}{
			"Abs":   math.Abs,
			"Acos":  math.Acos,
			"Asin":  math.Asin,
			"Atan":  math.Atan,
			"Atan2": math.Atan2,
			"Ceil":  math.Ceil,
			"Cos":   math.Cos,
			"Exp":   math.Exp,
			"Floor": math.Floor,
			"Log":   math.Log,
			"Log10": math.Log10,
			"Log2":  math.Log2,
			"Max":   math.Max,
			"Min":   math.Min,
			"Mod":   math.Mod,
			"Pow":   math.Pow,
			"Round": math.Round,
			"Sin":   math.Sin,
			"Sqrt":  math.Sqrt,
			"Tan":   math.Tan,
			"Trunc": math.Trunc,
			"IsNaN": math.IsNaN,
			"IsInf": math.IsInf,
		},
		Constants: map[string]interface{}{
			"E":          math.E,
			"Pi":         math.Pi,
			"Phi":        math.Phi,
			"Sqrt2":      math.Sqrt2,
			"SqrtE":      math.SqrtE,
			"SqrtPi":     math.SqrtPi,
			"SqrtPhi":    math.SqrtPhi,
			"Ln2":        math.Ln2,
			"Ln10":       math.Ln10,
			"MaxFloat64": math.MaxFloat64,
			"MaxInt":     math.MaxInt,
			"MinInt":     math.MinInt,
		},
	})

	// time 包
	pr.Register("time", &Package{
		Name: "time",
		Functions: map[string]interface{}{
			"Now":           time.Now,
			"Sleep":         time.Sleep,
			"Since":         time.Since,
			"Until":         time.Until,
			"Date":          time.Date,
			"Parse":         time.Parse,
			"ParseDuration": time.ParseDuration,
			"After":         time.After,
			"NewTicker":     time.NewTicker,
			"NewTimer":      time.NewTimer,
			"Tick":          time.Tick,
		},
		Types: map[string]reflect.Type{
			"Time":     reflect.TypeOf(time.Time{}),
			"Duration": reflect.TypeOf(time.Duration(0)),
			"Location": reflect.TypeOf((*time.Location)(nil)).Elem(),
			"Ticker":   reflect.TypeOf((*time.Ticker)(nil)).Elem(),
			"Timer":    reflect.TypeOf((*time.Timer)(nil)).Elem(),
		},
		Constants: map[string]interface{}{
			"Nanosecond":  time.Nanosecond,
			"Microsecond": time.Microsecond,
			"Millisecond": time.Millisecond,
			"Second":      time.Second,
			"Minute":      time.Minute,
			"Hour":        time.Hour,
			"RFC3339":     time.RFC3339,
			"RFC1123":     time.RFC1123,
		},
		Variables: map[string]interface{}{
			"Local": time.Local,
			"UTC":   time.UTC,
		},
	})

	// sync 包
	pr.Register("sync", &Package{
		Name: "sync",
		Types: map[string]reflect.Type{
			"Mutex":     reflect.TypeOf(sync.Mutex{}),
			"RWMutex":   reflect.TypeOf(sync.RWMutex{}),
			"WaitGroup": reflect.TypeOf(sync.WaitGroup{}),
			"Once":      reflect.TypeOf(sync.Once{}),
			"Map":       reflect.TypeOf(sync.Map{}),
			"Cond":      reflect.TypeOf((*sync.Cond)(nil)).Elem(),
		},
	})

	// errors 包
	pr.Register("errors", &Package{
		Name: "errors",
		Functions: map[string]interface{}{
			"New":    errors.New,
			"Is":     errors.Is,
			"As":     errors.As,
			"Unwrap": errors.Unwrap,
		},
	})

	// sort 包
	pr.Register("sort", &Package{
		Name: "sort",
		Functions: map[string]interface{}{
			"Ints":              sort.Ints,
			"Float64s":          sort.Float64s,
			"Strings":           sort.Strings,
			"IntsAreSorted":     sort.IntsAreSorted,
			"Float64sAreSorted": sort.Float64sAreSorted,
			"StringsAreSorted":  sort.StringsAreSorted,
			"Search":            sort.Search,
			"SearchInts":        sort.SearchInts,
			"SearchFloat64s":    sort.SearchFloat64s,
			"SearchStrings":     sort.SearchStrings,
			"Slice":             sort.Slice,
			"SliceStable":       sort.SliceStable,
			"SliceIsSorted":     sort.SliceIsSorted,
		},
	})

	// math/rand 包
	pr.Register("math/rand", &Package{
		Name: "rand",
		Functions: map[string]interface{}{
			"Int":     rand.Int,
			"Intn":    rand.Intn,
			"Int31":   rand.Int31,
			"Int31n":  rand.Int31n,
			"Int63":   rand.Int63,
			"Int63n":  rand.Int63n,
			"Float32": rand.Float32,
			"Float64": rand.Float64,
			"Seed":    rand.Seed,
			"Shuffle": rand.Shuffle,
			"Perm":    rand.Perm,
		},
		Types: map[string]reflect.Type{
			"Rand": reflect.TypeOf((*rand.Rand)(nil)).Elem(),
		},
	})

	// encoding/json 包
	pr.Register("encoding/json", &Package{
		Name: "json",
		Functions: map[string]interface{}{
			"Marshal":       json.Marshal,
			"Unmarshal":     json.Unmarshal,
			"MarshalIndent": json.MarshalIndent,
			"NewDecoder":    json.NewDecoder,
			"NewEncoder":    json.NewEncoder,
			"Compact":       json.Compact,
			"Indent":        json.Indent,
			"Valid":         json.Valid,
		},
		Types: map[string]reflect.Type{
			"Decoder":    reflect.TypeOf((*json.Decoder)(nil)).Elem(),
			"Encoder":    reflect.TypeOf((*json.Encoder)(nil)).Elem(),
			"RawMessage": reflect.TypeOf(json.RawMessage{}),
			"Number":     reflect.TypeOf(json.Number("")),
		},
	})

	// encoding/base64 包
	pr.Register("encoding/base64", &Package{
		Name: "base64",
		Functions: map[string]interface{}{
			"NewDecoder": base64.NewDecoder,
			"NewEncoder": base64.NewEncoder,
		},
		Variables: map[string]interface{}{
			"StdEncoding":    base64.StdEncoding,
			"URLEncoding":    base64.URLEncoding,
			"RawStdEncoding": base64.RawStdEncoding,
			"RawURLEncoding": base64.RawURLEncoding,
		},
	})

	// bytes 包
	pr.Register("bytes", &Package{
		Name: "bytes",
		Functions: map[string]interface{}{
			"Contains":        bytes.Contains,
			"Count":           bytes.Count,
			"Equal":           bytes.Equal,
			"EqualFold":       bytes.EqualFold,
			"HasPrefix":       bytes.HasPrefix,
			"HasSuffix":       bytes.HasSuffix,
			"Index":           bytes.Index,
			"Join":            bytes.Join,
			"Split":           bytes.Split,
			"Trim":            bytes.Trim,
			"TrimSpace":       bytes.TrimSpace,
			"ToLower":         bytes.ToLower,
			"ToUpper":         bytes.ToUpper,
			"NewBuffer":       bytes.NewBuffer,
			"NewBufferString": bytes.NewBufferString,
			"NewReader":       bytes.NewReader,
			"Compare":         bytes.Compare,
			"Replace":         bytes.Replace,
			"ReplaceAll":      bytes.ReplaceAll,
		},
		Types: map[string]reflect.Type{
			"Buffer": reflect.TypeOf(bytes.Buffer{}),
			"Reader": reflect.TypeOf(bytes.Reader{}),
		},
	})

	// io 包
	pr.Register("io", &Package{
		Name: "io",
		Functions: map[string]interface{}{
			"Copy":        io.Copy,
			"CopyN":       io.CopyN,
			"CopyBuffer":  io.CopyBuffer,
			"ReadAll":     io.ReadAll,
			"ReadFull":    io.ReadFull,
			"WriteString": io.WriteString,
			"NopCloser":   io.NopCloser,
			"LimitReader": io.LimitReader,
			"MultiReader": io.MultiReader,
			"MultiWriter": io.MultiWriter,
			"Pipe":        io.Pipe,
		},
		Variables: map[string]interface{}{
			"EOF":              io.EOF,
			"ErrClosedPipe":    io.ErrClosedPipe,
			"ErrUnexpectedEOF": io.ErrUnexpectedEOF,
			"Discard":          io.Discard,
		},
	})

	// os 包
	pr.Register("os", &Package{
		Name: "os",
		Functions: map[string]interface{}{
			"Open":        os.Open,
			"Create":      os.Create,
			"OpenFile":    os.OpenFile,
			"ReadFile":    os.ReadFile,
			"WriteFile":   os.WriteFile,
			"Remove":      os.Remove,
			"RemoveAll":   os.RemoveAll,
			"Mkdir":       os.Mkdir,
			"MkdirAll":    os.MkdirAll,
			"Rename":      os.Rename,
			"Stat":        os.Stat,
			"Lstat":       os.Lstat,
			"Getenv":      os.Getenv,
			"Setenv":      os.Setenv,
			"LookupEnv":   os.LookupEnv,
			"Getwd":       os.Getwd,
			"Chdir":       os.Chdir,
			"TempDir":     os.TempDir,
			"UserHomeDir": os.UserHomeDir,
			"Exit":        os.Exit,
			"Hostname":    os.Hostname,
			"Getpid":      os.Getpid,
			"Getppid":     os.Getppid,
		},
		Variables: map[string]interface{}{
			"Stdin":             os.Stdin,
			"Stdout":            os.Stdout,
			"Stderr":            os.Stderr,
			"Args":              os.Args,
			"PathSeparator":     os.PathSeparator,
			"PathListSeparator": os.PathListSeparator,
		},
		Constants: map[string]interface{}{
			"O_RDONLY": os.O_RDONLY,
			"O_WRONLY": os.O_WRONLY,
			"O_RDWR":   os.O_RDWR,
			"O_APPEND": os.O_APPEND,
			"O_CREATE": os.O_CREATE,
			"O_EXCL":   os.O_EXCL,
			"O_SYNC":   os.O_SYNC,
			"O_TRUNC":  os.O_TRUNC,
		},
	})

	// path 包
	pr.Register("path", &Package{
		Name: "path",
		Functions: map[string]interface{}{
			"Base":  path.Base,
			"Clean": path.Clean,
			"Dir":   path.Dir,
			"Ext":   path.Ext,
			"IsAbs": path.IsAbs,
			"Join":  path.Join,
			"Match": path.Match,
			"Split": path.Split,
		},
	})

	// path/filepath 包
	pr.Register("path/filepath", &Package{
		Name: "filepath",
		Functions: map[string]interface{}{
			"Abs":       filepath.Abs,
			"Base":      filepath.Base,
			"Clean":     filepath.Clean,
			"Dir":       filepath.Dir,
			"Ext":       filepath.Ext,
			"FromSlash": filepath.FromSlash,
			"Glob":      filepath.Glob,
			"IsAbs":     filepath.IsAbs,
			"Join":      filepath.Join,
			"Match":     filepath.Match,
			"Rel":       filepath.Rel,
			"Split":     filepath.Split,
			"SplitList": filepath.SplitList,
			"ToSlash":   filepath.ToSlash,
			"Walk":      filepath.Walk,
			"WalkDir":   filepath.WalkDir,
		},
	})

	// regexp 包
	pr.Register("regexp", &Package{
		Name: "regexp",
		Functions: map[string]interface{}{
			"Compile":     regexp.Compile,
			"MustCompile": regexp.MustCompile,
			"Match":       regexp.Match,
			"MatchString": regexp.MatchString,
			"QuoteMeta":   regexp.QuoteMeta,
		},
		Types: map[string]reflect.Type{
			"Regexp": reflect.TypeOf((*regexp.Regexp)(nil)).Elem(),
		},
	})

	// net/url 包
	pr.Register("net/url", &Package{
		Name: "url",
		Functions: map[string]interface{}{
			"Parse":           url.Parse,
			"ParseQuery":      url.ParseQuery,
			"ParseRequestURI": url.ParseRequestURI,
			"PathEscape":      url.PathEscape,
			"PathUnescape":    url.PathUnescape,
			"QueryEscape":     url.QueryEscape,
			"QueryUnescape":   url.QueryUnescape,
			"JoinPath":        url.JoinPath,
		},
		Types: map[string]reflect.Type{
			"URL":      reflect.TypeOf(url.URL{}),
			"Values":   reflect.TypeOf(url.Values{}),
			"Userinfo": reflect.TypeOf((*url.Userinfo)(nil)).Elem(),
		},
	})

	// net/http 包
	pr.Register("net/http", &Package{
		Name: "http",
		Functions: map[string]interface{}{
			"Get":        http.Get,
			"Post":       http.Post,
			"HandleFunc": http.HandleFunc,
		},
		Constants: map[string]interface{}{
			"StatusOK":                  http.StatusOK,
			"StatusNotFound":            http.StatusNotFound,
			"StatusInternalServerError": http.StatusInternalServerError,
			"StatusBadRequest":          http.StatusBadRequest,
			"StatusUnauthorized":        http.StatusUnauthorized,
			"StatusForbidden":           http.StatusForbidden,
		},
	})
}

// NewPackage 创建新包
func NewPackage(name string) *Package {
	return &Package{
		Name:      name,
		Functions: make(map[string]interface{}),
		Types:     make(map[string]reflect.Type),
		Variables: make(map[string]interface{}),
		Constants: make(map[string]interface{}),
	}
}

// AddFunction 添加函数
func (p *Package) AddFunction(name string, fn interface{}) {
	p.Functions[name] = fn
}

// AddType 添加类型
func (p *Package) AddType(name string, t reflect.Type) {
	p.Types[name] = t
}

// AddVariable 添加变量
func (p *Package) AddVariable(name string, v interface{}) {
	p.Variables[name] = v
}

// AddConstant 添加常量
func (p *Package) AddConstant(name string, c interface{}) {
	p.Constants[name] = c
}
