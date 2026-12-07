package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract"
)

func fixtureTool(name string) string {
	domain, _, ok := strings.Cut(name, "_")
	if !ok {
		return ""
	}
	if domain == "qimen" {
		return "qimen_chart"
	}
	name = strings.TrimSuffix(name, "_atomic")
	rest := name[len(domain)+1:]
	tokens := strings.Split(rest, "_")
	for i := len(tokens) - 1; i >= 0; i-- {
		switch tokens[i] {
		case "liunian", "liuyue", "liuri", "liushi", "xiaoyun", "xiaoxian", "bond", "chart":
			return domain + "_" + tokens[i]
		}
	}
	return ""
}

func TestOpenAPIMatchesCode(t *testing.T) {
	raw, err := os.ReadFile("openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Components struct {
			Schemas map[string]json.RawMessage `json:"schemas"`
		} `json:"components"`
		Paths map[string]map[string]struct {
			RequestBody struct {
				Content map[string]struct {
					Schema struct {
						Ref string `json:"$ref"`
					} `json:"schema"`
				} `json:"content"`
			} `json:"requestBody"`
			Responses map[string]struct {
				Content map[string]struct {
					Schema struct {
						Ref string `json:"$ref"`
					} `json:"schema"`
				} `json:"content"`
			} `json:"responses"`
		} `json:"paths"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	schemas, err := apicontract.MethodSchemas()
	if err != nil {
		t.Fatal(err)
	}
	for _, ms := range schemas {
		p, ok := doc.Paths["/mingligo/api/"+ms.Name]
		if !ok {
			t.Errorf("openapi missing /mingligo/api/%s", ms.Name)
			continue
		}
		inRef := p["post"].RequestBody.Content["application/json"].Schema.Ref
		outRef := p["post"].Responses["200"].Content["application/json"].Schema.Ref
		inputName, outputName := namedComponentNames(ms.Name)
		if inRef != "#/components/schemas/"+inputName {
			t.Errorf("%s input schema ref = %q, want %q", ms.Name, inRef, "#/components/schemas/"+inputName)
		}
		if outRef != "#/components/schemas/"+outputName {
			t.Errorf("%s output schema ref = %q, want %q", ms.Name, outRef, "#/components/schemas/"+outputName)
		}
		if !bytes.Equal(compact(doc.Components.Schemas[inputName]), compact(ms.Input)) {
			t.Errorf("%s input schema drift: openapi vs code", ms.Name)
		}
		if !bytes.Equal(compact(doc.Components.Schemas[outputName]), compact(ms.Output)) {
			t.Errorf("%s output schema drift: openapi vs code", ms.Name)
		}
	}
}

func namedComponentNames(operationID string) (string, string) {
	parts := strings.Split(operationID, "_")
	name := make([]byte, 0, len(operationID))
	for _, part := range parts {
		if part == "" {
			continue
		}
		name = append(name, []byte(strings.ToUpper(part[:1])+part[1:])...)
	}
	pascal := string(name)
	return pascal + "Input", pascal + "Output"
}

func compact(b json.RawMessage) []byte {
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return b
	}
	out, _ := json.Marshal(v)
	return out
}

func TestAllMethodSchemasResolveForValidation(t *testing.T) {
	validators, err := newMethodValidators()
	if err != nil {
		t.Fatal(err)
	}
	names := apicontract.MethodNames()
	if len(validators) != len(names) {
		t.Fatalf("validator count = %d, want %d", len(validators), len(names))
	}
	for _, name := range names {
		validator := validators[name]
		if validator.input == nil || validator.output == nil {
			t.Errorf("%s has no resolved input/output validator", name)
		}
		if err := validateSchema(validator.output, name, "output", []byte(`{"__unexpected__":true}`)); err == nil {
			t.Errorf("%s accepted an output outside its contract", name)
		}
	}
}

func TestAllRoutesHTTPContract(t *testing.T) {
	openapi, err := os.ReadFile("openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("BASE_PATH", "/mingligo/api")
	server, basePath, err := newServer(openapi)
	if err != nil {
		t.Fatal(err)
	}
	if basePath != "/mingligo/api" {
		t.Fatalf("base path = %q", basePath)
	}
	// newServer already returns the security/recovery-wrapped handler.
	handler := server

	dir := filepath.Join("testdata", "wire_inputs")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	covered := map[string]bool{}
	// Methods without wire fixtures: exercise with inline representative inputs.
	inline := map[string]string{
		"time_now":           `{"timezone":"Asia/Shanghai"}`,
		"subject_candidates": `{"calendar_kind":"solar","recorded_date":"1990-05-20","record_timezone":"Asia/Shanghai","recorded_time":"11:49","longitude":116.4,"subject_gender":"male"}`,
		"city_info":          `{"city":"北京"}`,
		"huangli_days":       `{"standard_time":"2024-06-15T12:00:00+08:00","count":1,"event":"sign"}`,
		"bazhai_chart":       `{"subject":{"standard_time":"1984-06-15T12:00:00+08:00","gender":"male"}}`,
		"bazhai_layout":      `{"ming_gua":"乾","men_gua":"坤","master_gua":"艮","stove_gua":"兑"}`,
		"xuankong_chart":     `{"standard_time":"2026-07-31T12:00:00+08:00","zuo_shan":2,"xiang_shan":14}`,
		"xuankong_liunian":   `{"standard_time":"2026-06-15T12:00:00+08:00","zuo_shan":2,"xiang_shan":14}`,
		"liuyao_qigua":       `{"origin":{"fang_shi":"yaos","yao_zhi":[7,8,7,8,7,8]},"qi_gua_qing_jing":{"shi_jian":"2026-06-15T12:00:00+08:00","jing_du":116.4,"focus":{"kind":"qu_yong","qu_yong":"官鬼"}}}`,
	}
	// liuyao_chart consumes the qigua event produced above.
	for name, in := range inline {
		body, code := callHTTP(t, handler, name, json.RawMessage(in))
		if code != http.StatusOK {
			t.Fatalf("%s inline: status %d body %s", name, code, body)
		}
		covered[name] = true
	}
	// liuyao_chart consumes the qigua event produced by liuyao_qigua (chained).
	qiguaOut, code := callHTTP(t, handler, "liuyao_qigua", json.RawMessage(inline["liuyao_qigua"]))
	if code != http.StatusOK {
		t.Fatalf("qigua chain: status %d", code)
	}
	var qg struct {
		QiGua json.RawMessage `json:"qi_gua"`
	}
	if err := json.Unmarshal(qiguaOut, &qg); err != nil {
		t.Fatal(err)
	}
	chartIn, _ := json.Marshal(map[string]any{"qi_gua": qg.QiGua})
	body, code := callHTTP(t, handler, "liuyao_chart", chartIn)
	if code != http.StatusOK {
		t.Fatalf("liuyao_chart chain: status %d body %s", code, body)
	}
	covered["liuyao_chart"] = true

	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		method := fixtureTool(strings.TrimSuffix(e.Name(), ".json"))
		if method == "" {
			t.Fatalf("cannot map fixture %s", e.Name())
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		var f struct {
			Input json.RawMessage `json:"input"`
		}
		if err := json.Unmarshal(raw, &f); err != nil {
			t.Fatal(err)
		}
		body, code := callHTTP(t, handler, method, f.Input)
		if code != http.StatusOK {
			t.Fatalf("%s (%s): status %d body %s", method, e.Name(), code, body)
		}
		if len(body) == 0 || string(body) == "null" {
			t.Fatalf("%s: empty output", method)
		}
		body2, code2 := callHTTP(t, handler, method, f.Input)
		if code2 != http.StatusOK || !bytes.Equal(body, body2) {
			t.Errorf("%s: non-deterministic output", method)
		}
		covered[method] = true
	}
	// every published method must have at least one exercised fixture
	for _, name := range apicontract.MethodNames() {
		if !covered[name] {
			t.Errorf("%s has no exercised fixture", name)
		}
	}
}

func callHTTP(t *testing.T, handler http.Handler, method string, input json.RawMessage) ([]byte, int) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/mingligo/api/"+method, bytes.NewReader(input))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec.Body.Bytes(), rec.Code
}
