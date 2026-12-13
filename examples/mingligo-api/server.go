// mingligo-api serves the reference HTTP adapter over the MingliGo domain core.
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/ml8s/mingligo/pkg/bazi"
	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/huangli"
	"github.com/ml8s/mingligo/pkg/liuyao"
	"github.com/ml8s/mingligo/pkg/qimen"
	"github.com/ml8s/mingligo/pkg/tables"
	"github.com/ml8s/mingligo/pkg/tianwen"
	"github.com/ml8s/mingligo/pkg/ziwei"

	"github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract"
	"github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
)

// route binds one MCP-equivalent method name to a typed pure handler.
// The HTTP layer only decodes the body, calls the domain handler, and writes
// the returned domain View back — no 命理 logic, no key rewriting.
type route struct {
	method  string
	handler func(context.Context, json.RawMessage) (any, error)
}

func typedRoute[In any, Out any](
	name string,
	fn func(context.Context, In) (Out, error),
) route {
	return route{
		method: name,
		handler: func(ctx context.Context, raw json.RawMessage) (any, error) {
			var in In
			if err := json.Unmarshal(raw, &in); err != nil {
				return nil, fmt.Errorf("invalid input: %w", err)
			}
			return fn(ctx, in)
		},
	}
}

func routes() []route {
	return []route{
		typedRoute("time_now", apicontract.TimeNow),
		typedRoute("subject_candidates", apicontract.TianwenSubjectCandidates),
		typedRoute("city_info", apicontract.CityInfo),
		typedRoute("huangli_days", apicontract.HuangliDays),
		typedRoute("bazi_chart", apicontract.BaziChart),
		typedRoute("bazi_bond", apicontract.BaziBond),
		typedRoute("bazi_liunian", apicontract.BaziLiunian),
		typedRoute("bazi_liuyue", apicontract.BaziLiuyue),
		typedRoute("bazi_liuri", apicontract.BaziLiuri),
		typedRoute("bazi_liushi", apicontract.BaziLiushi),
		typedRoute("bazi_xiaoyun", apicontract.BaziXiaoyun),
		typedRoute("bazhai_chart", apicontract.BazhaiChart),
		typedRoute("bazhai_layout", apicontract.BazhaiLayout),
		typedRoute("xuankong_chart", apicontract.XuankongChartCompute),
		typedRoute("xuankong_liunian", apicontract.XuankongLiunian),
		typedRoute("liuyao_qigua", apicontract.LiuyaoQigua),
		typedRoute("liuyao_chart", apicontract.LiuyaoChart),
		typedRoute("ziwei_chart", apicontract.ZiweiChart),
		typedRoute("ziwei_liunian", apicontract.ZiweiLiunian),
		typedRoute("ziwei_liuyue", apicontract.ZiweiLiuyue),
		typedRoute("ziwei_liuri", apicontract.ZiweiLiuri),
		typedRoute("ziwei_liushi", apicontract.ZiweiLiushi),
		typedRoute("ziwei_xiaoxian", apicontract.ZiweiXiaoxian),
		typedRoute("ziwei_bond", apicontract.ZiweiBond),
		typedRoute("qimen_chart", apicontract.QimenChart),
	}
}

var tablesOnce sync.Once
var tablesErr error

func ensureTables() error {
	tablesOnce.Do(func() { tablesErr = tables.Load() })
	return tablesErr
}

// methodValidators owns both directions of one published method contract.
type methodValidators struct {
	input  *jsonschema.Resolved
	output *jsonschema.Resolved
}

// newMethodValidators resolves every published input and response schema once.
// Input validation enforces the public wire contract before typed decoding;
// output validation turns a handler/type drift into an HTTP 500 instead of
// silently publishing a contract-breaking View.
func newMethodValidators() (map[string]methodValidators, error) {
	methods, err := apicontract.MethodSchemas()
	if err != nil {
		return nil, err
	}
	validators := make(map[string]methodValidators, len(methods))
	for _, method := range methods {
		input, err := resolveSchema(method.Input, method.Name, "input")
		if err != nil {
			return nil, err
		}
		output, err := resolveSchema(method.Output, method.Name, "output")
		if err != nil {
			return nil, err
		}
		validators[method.Name] = methodValidators{input: input, output: output}
	}
	return validators, nil
}

func resolveSchema(raw json.RawMessage, method, direction string) (*jsonschema.Resolved, error) {
	var schema jsonschema.Schema
	if err := json.Unmarshal(raw, &schema); err != nil {
		return nil, fmt.Errorf("decode %s %s schema: %w", method, direction, err)
	}
	resolved, err := schema.Resolve(nil)
	if err != nil {
		return nil, fmt.Errorf("resolve %s %s schema: %w", method, direction, err)
	}
	return resolved, nil
}

func validateSchema(
	resolved *jsonschema.Resolved,
	method, direction string,
	body []byte,
) error {
	var instance any
	if err := json.Unmarshal(body, &instance); err != nil {
		return fmt.Errorf("decode %s %s: %w", method, direction, err)
	}
	if err := resolved.Validate(instance); err != nil {
		return fmt.Errorf("validate %s %s: %w", method, direction, err)
	}
	return nil
}

const defaultBasePath = "/mingligo/api"

type problem struct {
	Type      string `json:"type"`
	Title     string `json:"title"`
	Status    int    `json:"status"`
	Detail    string `json:"detail,omitempty"`
	Instance  string `json:"instance,omitempty"`
	RequestID string `json:"request_id,omitempty"`
}

func normalizeBasePath(value string) string {
	if value == "" {
		return defaultBasePath
	}
	if !strings.HasPrefix(value, "/") {
		value = "/" + value
	}
	return strings.TrimSuffix(value, "/")
}

func newServer(openapi []byte) (http.Handler, string, error) {
	basePath := normalizeBasePath(os.Getenv("BASE_PATH"))
	if err := ensureTables(); err != nil {
		return nil, basePath, fmt.Errorf("load domain tables: %w", err)
	}
	validators, err := newMethodValidators()
	if err != nil {
		return nil, basePath, fmt.Errorf("load output schemas: %w", err)
	}
	mux := http.NewServeMux()
	knownMethods := make(map[string]bool)
	for _, r := range routes() {
		rt := r // capture
		path := basePath + "/" + rt.method
		knownMethods[path] = true
		mux.HandleFunc("POST "+path, func(w http.ResponseWriter, req *http.Request) {
			if !hasJSONContentType(req.Header.Get("Content-Type")) {
				writeProblem(w, basePath+"/"+rt.method, http.StatusUnsupportedMediaType,
					"urn:mingligo:problem:unsupported-media-type",
					"Content-Type must be application/json", requestID(req))
				return
			}
			req.Body = http.MaxBytesReader(w, req.Body, 2<<20)
			var raw json.RawMessage
			dec := json.NewDecoder(req.Body)
			if err := dec.Decode(&raw); err != nil {
				writeProblem(w, req.URL.Path, http.StatusBadRequest,
					"urn:mingligo:problem:invalid-json",
					"request body is not valid JSON", requestID(req))
				return
			}
			validator, ok := validators[rt.method]
			if !ok {
				writeInternalProblem(w, req, fmt.Errorf("input schema missing for %s", rt.method))
				return
			}
			if err := validateSchema(validator.input, rt.method, "input", raw); err != nil {
				writeProblem(w, req.URL.Path, http.StatusUnprocessableEntity,
					"urn:mingligo:problem:invalid-input",
					err.Error(), requestID(req))
				return
			}
			out, err := rt.handler(req.Context(), raw)
			if err != nil {
				if isClientInputError(err) {
					writeProblem(w, req.URL.Path, http.StatusUnprocessableEntity,
						"urn:mingligo:problem:invalid-input",
						err.Error(), requestID(req))
					return
				}
				writeInternalProblem(w, req, fmt.Errorf("%s: %w", rt.method, err))
				return
			}
			body, err := json.Marshal(out)
			if err != nil {
				writeInternalProblem(w, req, fmt.Errorf("marshal %s output: %w", rt.method, err))
				return
			}
			if err := validateSchema(validator.output, rt.method, "output", body); err != nil {
				writeInternalProblem(w, req, fmt.Errorf("validate %s output: %w", rt.method, err))
				return
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(body)
		})
	}
	mux.HandleFunc("GET "+basePath+"/openapi.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write(openapi)
	})
	mux.HandleFunc("GET /livez", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte(`{"status":"live"}`))
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	})
	// Exact routes above win over this fallback. Here we turn protocol misses
	// into the public Problem Details contract instead of ServeMux's plain text.
	mux.HandleFunc("/", func(w http.ResponseWriter, req *http.Request) {
		switch {
		case req.URL.Path == basePath || strings.HasPrefix(req.URL.Path, basePath+"/"):
			if knownMethods[req.URL.Path] {
				writeProblem(w, req.URL.Path, http.StatusMethodNotAllowed,
					"urn:mingligo:problem:method-not-allowed",
					"domain methods require POST", requestID(req))
				return
			}
			writeProblem(w, req.URL.Path, http.StatusNotFound,
				"urn:mingligo:problem:method-not-found",
				"unknown domain method", requestID(req))
		default:
			writeProblem(w, req.URL.Path, http.StatusNotFound,
				"urn:mingligo:problem:not-found", "not found", requestID(req))
		}
	})
	return securityHeaders(recoverInternal(basePath, mux)), basePath, nil
}

func hasJSONContentType(value string) bool {
	mediaType, _, err := mime.ParseMediaType(value)
	return err == nil && mediaType == "application/json"
}

// isClientInputError reports whether err is a deterministic function of the
// request input: out-of-range time or longitude, unknown closed symbols,
// invalid dates, castings, or method combinations. The domain core only
// returns input-derived errors; anything outside this sentinel set is an
// internal invariant failure and is reported as 500 without leaking internals.
func isClientInputError(err error) bool {
	return errors.Is(err, tianwen.ErrUnsupportedTime) ||
		errors.Is(err, tianwen.ErrInvalidLongitude) ||
		errors.Is(err, tianwen.ErrInvalidDate) ||
		errors.Is(err, shared.ErrInvalidInput) ||
		errors.Is(err, ganzhi.ErrUnknownSymbol) ||
		errors.Is(err, liuyao.ErrInvalidCasting) ||
		errors.Is(err, liuyao.ErrInvalidChart) ||
		errors.Is(err, qimen.ErrUnknownMethod) ||
		errors.Is(err, qimen.ErrInvalidYongShen) ||
		errors.Is(err, huangli.ErrInvalidQuery) ||
		errors.Is(err, bazi.ErrInvalidCore) ||
		errors.Is(err, ziwei.ErrInvalidCore) ||
		errors.Is(err, ziwei.ErrInvalidFlowContext) ||
		errors.Is(err, ziwei.ErrInvalidBondSideFacts)
}

func requestID(req *http.Request) string {
	id := strings.TrimSpace(req.Header.Get("X-Request-Id"))
	if id != "" && len(id) <= 128 {
		return id
	}
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return ""
	}
	return hex.EncodeToString(b[:])
}

func writeProblem(w http.ResponseWriter, instance string, status int, kind, detail, id string) {
	problem := problem{
		Type: kind, Title: problemTitle(kind), Status: status,
		Detail: detail, Instance: instance, RequestID: id,
	}
	w.Header().Set("Content-Type", "application/problem+json; charset=utf-8")
	w.Header().Set("X-Request-Id", id)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(problem)
}

func writeInternalProblem(w http.ResponseWriter, req *http.Request, err error) {
	slog.ErrorContext(req.Context(), "domain api internal error",
		"request_id", requestID(req),
		"path", req.URL.Path,
		"error", err,
	)
	writeProblem(w, req.URL.Path, http.StatusInternalServerError,
		"urn:mingligo:problem:internal-error", "internal error", requestID(req))
}

func problemTitle(kind string) string {
	switch kind {
	case "urn:mingligo:problem:invalid-json":
		return "Invalid JSON"
	case "urn:mingligo:problem:unsupported-media-type":
		return "Unsupported media type"
	case "urn:mingligo:problem:method-not-found":
		return "Method not found"
	case "urn:mingligo:problem:method-not-allowed":
		return "Method not allowed"
	case "urn:mingligo:problem:invalid-input":
		return "Invalid input"
	case "urn:mingligo:problem:internal-error":
		return "Internal error"
	default:
		return "Request failed"
	}
}

// securityHeaders keeps JSON responses out of browsing contexts. TLS/HSTS
// policy remains owned by the edge so it is configured once for public ingress.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		header := w.Header()
		header.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, req)
	})
}

// recoverInternal ensures an adapter panic becomes a sanitized Problem Details
// response rather than a dropped connection.
func recoverInternal(_ string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		id := requestID(req)
		req.Header.Set("X-Request-Id", id)
		w.Header().Set("X-Request-Id", id)
		defer func() {
			if recovered := recover(); recovered != nil {
				writeInternalProblem(w, req, fmt.Errorf("panic: %v", recovered))
			}
		}()
		next.ServeHTTP(w, req)
	})
}

func main() {
	if err := run(); err != nil {
		os.Exit(1)
	}
}

// run executes the server lifecycle and returns the failure the process exits
// with, keeping os.Exit out of defer scope.
func run() error {
	switch {
	case len(os.Args) == 2 && os.Args[1] == "-livez":
		return runOpsProbe("/livez")
	case len(os.Args) == 2 && os.Args[1] == "-readyz":
		return runOpsProbe("/readyz")
	}
	openapi, err := loadOpenAPI()
	if err != nil {
		slog.Error("read openapi.json (run gen_openapi first)", "error", err)
		return err
	}
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":18082"
	}
	server, basePath, err := newServer(bytes.Clone(openapi))
	if err != nil {
		slog.Error("start domain api", "error", err)
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           server,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	slog.Info("mingligo-api listening",
		"addr", addr,
		"base_path", basePath,
		"routes", len(routes()),
	)
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- httpServer.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			slog.Error("domain api stopped unexpectedly", "error", err)
			return err
		}
		return nil
	}

	slog.Info("domain api shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		slog.Error("domain api shutdown", "error", err)
		return err
	}
	if err := <-serverErr; err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("domain api listener", "error", err)
		return err
	}
	return nil
}

// runOpsProbe performs a container ops probe against the local listener.
func runOpsProbe(endpoint string) error {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":18082"
	}
	url := "http://127.0.0.1:" + strings.TrimPrefix(addr, ":") + endpoint
	resp, err := http.Get(url)
	if err != nil {
		slog.Error("ops probe failed", "endpoint", endpoint, "error", err)
		return err
	}
	status := resp.StatusCode
	_ = resp.Body.Close()
	if status != http.StatusOK {
		slog.Error("ops probe failed", "endpoint", endpoint, "status", resp.Status)
		return fmt.Errorf("%s failed with status %s", endpoint, resp.Status)
	}
	return nil
}

func loadOpenAPI() ([]byte, error) {
	if path := os.Getenv("MINGLIGO_OPENAPI_PATH"); path != "" {
		if data, err := os.ReadFile(path); err == nil {
			return data, nil
		}
	}
	data, err := os.ReadFile("openapi.json")
	if err == nil {
		return data, nil
	}
	// deployed layout: openapi.json sits next to the binary
	if exe, exeErr := os.Executable(); exeErr == nil {
		if data, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "openapi.json")); err == nil {
			return data, nil
		}
	}
	// source-tree layout when run with `go run` from the repo root
	return os.ReadFile(filepath.Join("examples", "mingligo-api", "openapi.json"))
}
