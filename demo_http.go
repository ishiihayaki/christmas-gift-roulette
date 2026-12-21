// 単独起動版の接続例。自作のHandlerへ切り替えるときはこのファイルを外す。
package main

import (
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

//go:embed frontend
var assets embed.FS

type StateResponse struct {
	SessionID         *string       `json:"sessionId"`
	Status            SessionStatus `json:"status"`
	Participants      []Participant `json:"participants"`
	CurrentIndex      int           `json:"currentIndex"`
	CurrentGiverID    *int          `json:"currentGiverId"`
	CurrentReceiverID *int          `json:"currentReceiverId"`
	CandidateIDs      []int         `json:"candidateIds"`
	History           []Pair        `json:"history"`
}

func toResponse(s Session) StateResponse {
	i := s.CurrentIndex
	r := StateResponse{Status: s.Status, Participants: s.Participants, CurrentIndex: i, CandidateIDs: candidateIDs(s)}
	if s.Status != Idle {
		r.SessionID = &s.SessionID
	}
	if s.Status == Ready || s.Status == ResultConfirmed {
		r.CurrentGiverID = &s.Pairs[i].GiverID
	}
	if s.Status == ResultConfirmed {
		r.CurrentReceiverID = &s.Pairs[i].ReceiverID
		i++
	}
	r.History = append([]Pair{}, s.Pairs[:i]...)
	return r
}
func writeJSON(w http.ResponseWriter, n int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(n)
	if e := json.NewEncoder(w).Encode(data); e != nil {
		log.Print(e)
	}
}
func problem(w http.ResponseWriter, n int, code, msg string) {
	writeJSON(w, n, map[string]any{"error": map[string]string{"code": code, "message": msg}})
}
func writeError(w http.ResponseWriter, e error) {
	var ne *NameError
	switch {
	case errors.As(e, &ne):
		problem(w, 422, ne.Code, map[string]string{"INVALID_COUNT": "人数を2〜30人にしてください。", "EMPTY_NAME": "全員の名前を入力してください。", "NAME_TOO_LONG": "名前は10文字以内です。", "DUPLICATE_NAME": "重複する名前を変更してください。"}[ne.Code])
	case errors.Is(e, ErrSessionMismatch):
		problem(w, 409, "SESSION_MISMATCH", "交換会が変わりました。")
	case errors.Is(e, ErrIndexMismatch):
		problem(w, 409, "INDEX_MISMATCH", "進行位置が変わりました。")
	case errors.Is(e, ErrInvalidState):
		problem(w, 409, "INVALID_STATE", "現在の状態では操作できません。")
	case errors.Is(e, ErrGenerationFailed):
		problem(w, 500, "GENERATION_FAILED", "組み合わせを作れませんでした。もう一度開始してください。")
	default:
		log.Print(e)
		problem(w, 500, "STORAGE_ERROR", "保存状態を確認できません。進行を止めてコンソールを確認してください。")
	}
}
func bad(w http.ResponseWriter) {
	problem(w, 400, "INVALID_REQUEST", "入力形式を確認してください。")
}
func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	mt, _, e := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if e != nil || mt != "application/json" {
		problem(w, 415, "UNSUPPORTED_MEDIA_TYPE", "JSON形式で送信してください。")
		return false
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(new(any)) != io.EOF {
		bad(w)
		return false
	}
	return true
}
func api(s *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		allow := map[string]string{"/api/session": "GET, POST, DELETE", "/api/session/draw": "POST", "/api/session/advance": "POST"}[path]
		if allow == "" {
			problem(w, 404, "NOT_FOUND", "APIが見つかりません。")
			return
		}
		var state Session
		var err error
		code := 200
		switch {
		case path == "/api/session" && r.Method == "GET":
			state, err = s.Snapshot()
		case path == "/api/session" && r.Method == "DELETE":
			id := r.URL.Query().Get("sessionId")
			if id == "" {
				bad(w)
				return
			}
			state, err = s.Reset(id)
		case path == "/api/session" && r.Method == "POST":
			var body struct {
				Participants []*string `json:"participants"`
			}
			if !decodeJSON(w, r, &body) {
				return
			}
			if body.Participants == nil {
				bad(w)
				return
			}
			names := make([]string, len(body.Participants))
			for i, p := range body.Participants {
				if p == nil {
					bad(w)
					return
				}
				names[i] = *p
			}
			state, err = s.Start(names)
			code = 201
		case r.Method == "POST":
			var body struct {
				SessionID    string `json:"sessionId"`
				CurrentIndex *int   `json:"currentIndex"`
			}
			if !decodeJSON(w, r, &body) {
				return
			}
			if body.SessionID == "" || body.CurrentIndex == nil {
				bad(w)
				return
			}
			if path == "/api/session/draw" {
				state, err = s.Draw(body.SessionID, *body.CurrentIndex)
			} else {
				state, err = s.Advance(body.SessionID, *body.CurrentIndex)
			}
		default:
			w.Header().Set("Allow", allow)
			problem(w, 405, "METHOD_NOT_ALLOWED", "操作方法を確認してください。")
			return
		}
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, code, toResponse(state))
	}
}
func launch() error {
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	dir := flag.String("data", filepath.Join(filepath.Dir(exe), "data"), "保存先")
	initData := flag.Bool("init", false, "新しい保存フォルダを作成")
	flag.Parse()
	const addr = "127.0.0.1:8787"
	ln, e := net.Listen("tcp", addr)
	if e != nil {
		return e
	}
	defer ln.Close()
	f := JSONStorage{*dir}
	if *initData {
		if e = f.Init(); e != nil {
			return e
		}
	}
	s, e := NewService(f)
	if e != nil {
		return e
	}
	sub, e := fs.Sub(assets, "frontend")
	if e != nil {
		return e
	}
	mime.AddExtensionType(".js", "text/javascript; charset=utf-8")
	mux := http.NewServeMux()
	mux.HandleFunc("/api/", api(s))
	mux.Handle("/", http.FileServer(http.FS(sub)))
	server := http.Server{ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if r.Host != addr || (origin != "" && origin != "http://"+addr) {
			http.Error(w, "Forbidden", 403)
			return
		}
		start := time.Now()
		mux.ServeHTTP(w, r)
		if strings.HasPrefix(r.URL.Path, "/api/") {
			log.Printf("%s %s %v", r.Method, r.URL.Path, time.Since(start))
		}
	})}
	fmt.Println("http://"+addr, "   保存先", *dir)
	return server.Serve(ln)
}
func main() {
	if e := launch(); e != nil {
		log.Println(e)
		fmt.Println("起動できません。二重起動と保存先を確認してください。復旧方法は START.md を参照。Enter で終了します。")
		fmt.Scanln()
		os.Exit(1)
	}
}
