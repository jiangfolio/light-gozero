package types

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func TestPageResponseEncoding(t *testing.T) {
	resp := OrgPageResp{
		Records: []OrgItem{},
		Total:   0,
		Size:    10,
		Current: 1,
		Pages:   0,
	}
	body, err := json.Marshal(resp)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"records":[],"current":1,"size":10,"total":0,"pages":0}`
	if string(body) != want {
		t.Fatalf("got %s, want %s", body, want)
	}
}

func TestOptionalPageParametersDistinguishOmittedAndZero(t *testing.T) {
	req := httptest.NewRequest("GET", "/?size=0", nil)
	var params OrgPageReq
	if err := httpx.Parse(req, &params); err != nil {
		t.Fatal(err)
	}
	if params.Current != nil {
		t.Fatalf("omitted current parsed as %d", *params.Current)
	}
	if params.Size == nil || *params.Size != 0 {
		t.Fatalf("explicit zero size was not preserved")
	}
}
