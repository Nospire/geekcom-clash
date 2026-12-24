package subscription

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"geekcom-clash/internal/paths"
)

func TestUpdateKeepsOldFileOnFailure(t *testing.T) {
	t.Setenv("GEEKCOM_CLASH_DIR", t.TempDir())
	t.Setenv("GEEKCOM_CLASH_MIHOMO", "/bin/true")
	answer, code := "proxies: [{name: one}]", 200
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(code)
		fmt.Fprint(w, answer)
	}))
	defer srv.Close()

	res, err := Add(srv.URL+"/home", nil)
	if err != nil || res.Name != "home" {
		t.Fatalf("add: %+v %v", res, err)
	}
	expect := func(want string) {
		t.Helper()
		if got, _ := os.ReadFile(paths.SubPath("home")); string(got) != want {
			t.Fatalf("file is %q, want %q", got, want)
		}
	}
	answer = "proxies: [{name: two}]"
	if err := Update("home", srv.URL); err != nil {
		t.Fatal(err)
	}
	expect(answer)

	good := answer
	answer = "broken"
	t.Setenv("GEEKCOM_CLASH_MIHOMO", "/bin/false")
	if Update("home", srv.URL) == nil {
		t.Fatal("a config the core rejects was accepted")
	}
	expect(good)
	code = 500
	if Update("home", srv.URL) == nil {
		t.Fatal("an error answer was accepted")
	}
	expect(good)
}
