package main

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDemoHTTP(t *testing.T) {
	m := &testStore{state: idleSession()}
	s := newTestService(t, m)
	check := func(method, path, body string, status int) StateResponse {
		t.Helper()
		r := httptest.NewRequest(method, "/api/session"+path, strings.NewReader(body))
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		api(s)(w, r)
		if w.Code != status || w.Header().Get("Cache-Control") != "no-store" || !json.Valid(w.Body.Bytes()) {
			t.Fatal(w.Code, w.Body.String())
		}
		var v StateResponse
		if status < 300 {
			var raw map[string]any
			if json.Unmarshal(w.Body.Bytes(), &raw) != nil || len(raw) != 8 || raw["pairs"] != nil || raw["history"] == nil {
				t.Fatal(raw)
			}
			if e := json.Unmarshal(w.Body.Bytes(), &v); e != nil {
				t.Fatal(e)
			}
		}
		return v
	}
	check("GET", "", "", 200)
	check("POST", "", "", 415)
	check("PUT", "", "", 405)
	check("POST", "", "{", 400)
	check("GET", "/other", "", 404)
	check("POST", "", "{\"participants\":[]}", 422)
	a := check("POST", "", "{\"participants\":[\"A\",\"B\"]}", 201)
	if len(a.History) != 0 || a.CurrentReceiverID != nil {
		t.Fatal(a)
	}
	id := *a.SessionID
	body := fmt.Sprintf(`{"sessionId":"%s","currentIndex":0}`, id)
	check("POST", "/draw", `{"sessionId":"a"}`, 400)
	b := check("POST", "/draw", body, 200)
	if len(b.History) != 1 || b.CurrentReceiverID == nil {
		t.Fatal(b)
	}
	check("POST", "/draw", body, 409)
	check("POST", "/advance", body, 200)
	check("DELETE", "?sessionId="+id, "", 200)
	m.fail = ErrUncertain
	check("POST", "", "{\"participants\":[\"A\",\"B\"]}", 500)
	check("GET", "", "", 500)
}

// Pair のタグは JavaScript が参照するキーと大文字・小文字まで一致させる。
func TestHistoryKeys(t *testing.T) {
	b, err := json.Marshal(Pair{GiverID: 1, ReceiverID: 2})
	var keys map[string]int
	if err != nil || json.Unmarshal(b, &keys) != nil || keys["giverId"] != 1 || keys["receiverId"] != 2 {
		t.Fatalf("Pair の JSON タグを確認してください: %s", b)
	}
}
