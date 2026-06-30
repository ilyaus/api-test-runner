package assert

import (
	"encoding/json"
	"testing"

	"github.com/ilyaus/api-test-runner/internal/httpexec"
	"github.com/ilyaus/api-test-runner/internal/model"
)

func raw(s string) *json.RawMessage { r := json.RawMessage([]byte(s)); return &r }

func TestStatusMismatch(t *testing.T) {
	d := Assert(model.ExpectedResult{StatusCode: 200}, httpexec.Response{StatusCode: 404})
	if len(d) != 1 || d[0].Kind != "status" || d[0].Expected != "200" || d[0].Actual != "404" {
		t.Fatalf("diffs = %+v", d)
	}
}

func TestHeaderTokenPresence(t *testing.T) {
	exp := model.ExpectedResult{StatusCode: 200, Headers: map[string]string{"X-Request-Id": "<present_string>"}}
	ok := httpexec.Response{StatusCode: 200, Headers: map[string]string{"X-Request-Id": "abc"}}
	if d := Assert(exp, ok); len(d) != 0 {
		t.Fatalf("expected pass, got %+v", d)
	}
	missing := httpexec.Response{StatusCode: 200, Headers: map[string]string{}}
	if d := Assert(exp, missing); len(d) != 1 || d[0].Kind != "header" {
		t.Fatalf("expected header diff, got %+v", d)
	}
}

func TestSemanticBodyMatchIgnoresExtraFields(t *testing.T) {
	exp := model.ExpectedResult{StatusCode: 200, Body: raw(`{"id":"<uuid>","name":"x","count":2}`)}
	actual := []byte(`{"id":"3b0f8d2a-1c4e-4f7a-9b2d-5e6f70819a2b","name":"x","count":2,"extra":"ignored"}`)
	if d := Assert(exp, httpexec.Response{StatusCode: 200, Body: actual}); len(d) != 0 {
		t.Fatalf("expected pass, got %+v", d)
	}
}

func TestBodyMissingFieldAndWrongValue(t *testing.T) {
	exp := model.ExpectedResult{StatusCode: 200, Body: raw(`{"id":"<uuid>","name":"x"}`)}
	actual := []byte(`{"name":"y"}`)
	d := Assert(exp, httpexec.Response{StatusCode: 200, Body: actual})
	if len(d) != 2 {
		t.Fatalf("want 2 diffs, got %+v", d)
	}
}

func TestUUIDTokenRejectsNonUUID(t *testing.T) {
	exp := model.ExpectedResult{StatusCode: 200, Body: raw(`{"id":"<uuid>"}`)}
	actual := []byte(`{"id":"not-a-uuid"}`)
	d := Assert(exp, httpexec.Response{StatusCode: 200, Body: actual})
	if len(d) != 1 || d[0].Path != "id" {
		t.Fatalf("want uuid diff, got %+v", d)
	}
}

func TestStringTokenRequiresString(t *testing.T) {
	exp := model.ExpectedResult{StatusCode: 200, Body: raw(`{"createdBy":"<string>"}`)}

	if d := Assert(exp, httpexec.Response{StatusCode: 200, Body: []byte(`{"createdBy":"test-user"}`)}); len(d) != 0 {
		t.Fatalf("expected string token to pass, got %+v", d)
	}

	d := Assert(exp, httpexec.Response{StatusCode: 200, Body: []byte(`{"createdBy":123}`)})
	if len(d) != 1 || d[0].Path != "createdBy" || d[0].Expected != "<string>" {
		t.Fatalf("want string token diff, got %+v", d)
	}
}

func TestNumberTokenRequiresJSONNumber(t *testing.T) {
	exp := model.ExpectedResult{StatusCode: 200, Body: raw(`{"replyCount":"<number>"}`)}

	if d := Assert(exp, httpexec.Response{StatusCode: 200, Body: []byte(`{"replyCount":2}`)}); len(d) != 0 {
		t.Fatalf("expected number token to pass, got %+v", d)
	}

	d := Assert(exp, httpexec.Response{StatusCode: 200, Body: []byte(`{"replyCount":"2"}`)})
	if len(d) != 1 || d[0].Path != "replyCount" || d[0].Expected != "<number>" {
		t.Fatalf("want number token diff, got %+v", d)
	}
}

func TestDatetimeTokenRequiresRFC3339String(t *testing.T) {
	exp := model.ExpectedResult{StatusCode: 200, Body: raw(`{"createdAt":"<datetime>"}`)}

	if d := Assert(exp, httpexec.Response{StatusCode: 200, Body: []byte(`{"createdAt":"2026-06-15T12:00:01Z"}`)}); len(d) != 0 {
		t.Fatalf("expected datetime token to pass, got %+v", d)
	}

	d := Assert(exp, httpexec.Response{StatusCode: 200, Body: []byte(`{"createdAt":"06/15/2026 12:00:01"}`)})
	if len(d) != 1 || d[0].Path != "createdAt" || d[0].Expected != "<datetime>" {
		t.Fatalf("want datetime token diff, got %+v", d)
	}
}

func TestNestedAndArrayMatching(t *testing.T) {
	exp := model.ExpectedResult{StatusCode: 200, Body: raw(`{"meta":{"ok":true},"items":["<present_string>"]}`)}
	actual := []byte(`{"meta":{"ok":true,"x":1},"items":["a","b"]}`)
	if d := Assert(exp, httpexec.Response{StatusCode: 200, Body: actual}); len(d) != 0 {
		t.Fatalf("expected pass, got %+v", d)
	}
}

func TestNumberTokenDoesNotApplyToHeaders(t *testing.T) {
	exp := model.ExpectedResult{StatusCode: 200, Headers: map[string]string{"X-Count": "<number>"}}
	resp := httpexec.Response{StatusCode: 200, Headers: map[string]string{"X-Count": "2"}}

	d := Assert(exp, resp)
	if len(d) != 1 || d[0].Kind != "header" || d[0].Expected != "<number>" {
		t.Fatalf("want header diff for unsupported <number> header use, got %+v", d)
	}
}

func TestNumberTokenDoesNotApplyToEmbeddedStringPatterns(t *testing.T) {
	exp := model.ExpectedResult{StatusCode: 200, Headers: map[string]string{"Location": "/notes/<number>"}}
	resp := httpexec.Response{StatusCode: 200, Headers: map[string]string{"Location": "/notes/2"}}

	d := Assert(exp, resp)
	if len(d) != 1 || d[0].Kind != "header" || d[0].Expected != "/notes/<number>" {
		t.Fatalf("want header diff for unsupported embedded <number>, got %+v", d)
	}
}
