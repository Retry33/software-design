package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"vyshbuild/internal/remote"
	"vyshbuild/internal/web"
	"vyshbuild/services/gateway/internal/adapters/clients"
	"vyshbuild/services/gateway/internal/application"
)

const submissionID = "9fdb8821-a22e-43d2-8b5a-51a899cb5ad7"
const base = "/api/v1/submissions"

func uploadRequest(t *testing.T, student, name, key string, data []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("student_id", student); err != nil {
		t.Fatal(err)
	}
	if err := writer.WriteField("assignment_id", "hw"); err != nil {
		t.Fatal(err)
	}
	if name != "" {
		part, err := writer.CreateFormFile("file", name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = part.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", base, &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Idempotency-Key", key)
	return req
}

func TestUploadValidation(t *testing.T) {
	handler := Routes(application.Service{})
	for _, tc := range []struct {
		name, student, file, key string
		size, status             int
	}{
		{"empty student", "", "hw.zip", "", 1, 400},
		{"invalid characters", "a b", "hw.zip", "", 1, 400},
		{"missing file", "alice", "", "", 0, 400},
		{"long filename", "alice", strings.Repeat("x", 256), "", 1, 400},
		{"invalid key", "alice", "hw.zip", "bad", 1, 400},
		{"file limit", "alice", "hw.zip", "", remote.MaxFile + 1, 413},
		{"body limit", "alice", "hw.zip", "", remote.MaxFile + (65 << 10), 413},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, uploadRequest(t, tc.student, tc.file, tc.key, make([]byte, tc.size)))
			var p web.Problem
			if w.Code != tc.status || json.Unmarshal(w.Body.Bytes(), &p) != nil || p.Code == "" {
				t.Fatalf("%d: %s", w.Code, w.Body)
			}
		})
	}
}

func TestGatewayResponses(t *testing.T) {
	sub := application.Submission{ID: submissionID, Assignment: "hw", Student: "alice", Artifact: "sha", Filename: "hw.zip"}
	report := application.Report{ID: submissionID, Status: "FAILED"}
	upstream := http.NewServeMux()
	upstream.HandleFunc("POST /artifacts", func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		if err != nil || string(data) != "bytes" {
			t.Errorf("artifact %q, error %v", data, err)
		}
		web.JSON(w, 201, map[string]string{"id": "sha"})
	})
	upstream.HandleFunc("POST /submissions", func(w http.ResponseWriter, r *http.Request) {
		var in application.Submission
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil ||
			uuid.Validate(in.ID) != nil || in.Student != "alice" ||
			in.Filename != "hw.zip" || in.Artifact != "sha" {
			t.Errorf("submission %+v, error %v", in, err)
		}
		web.JSON(w, 201, in)
	})
	upstream.HandleFunc("POST /reports", func(w http.ResponseWriter, r *http.Request) {
		var in application.Submission
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			t.Error(err)
		}
		if in.ID == submissionID {
			web.Fail(w, &web.Problem{Status: 503, Code: "analysis_unavailable", Message: "offline"})
			return
		}
		web.JSON(w, 200, application.Report{ID: in.ID, Status: "PASSED", Success: true})
	})
	upstream.HandleFunc("GET /submissions/"+submissionID, func(w http.ResponseWriter, r *http.Request) {
		web.JSON(w, 200, sub)
	})
	upstream.HandleFunc("GET /reports/"+submissionID, func(w http.ResponseWriter, r *http.Request) {
		web.JSON(w, 200, report)
	})
	upstream.HandleFunc("GET /assignments/hw/submissions", func(w http.ResponseWriter, r *http.Request) {
		web.JSON(w, 200, []application.Submission{sub})
	})
	upstream.HandleFunc("GET /assignments/hw/reports", func(w http.ResponseWriter, r *http.Request) {
		web.JSON(w, 200, []application.Report{report})
	})
	upstream.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		web.Fail(w, &web.Problem{Status: 404, Code: "missing", Message: "unknown"})
	})
	server := httptest.NewServer(upstream)
	defer server.Close()
	c := remote.New("test", server.URL, 2*time.Second)
	handler := Routes(application.Service{
		Files:    clients.Store{Client: c},
		Registry: clients.Registry{Client: c},
		Analysis: clients.Analysis{Client: c},
	})
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, uploadRequest(t, " alice ", "hw.zip", "", []byte("bytes")))
	var result application.Result
	if w.Code != 201 || json.Unmarshal(w.Body.Bytes(), &result) != nil ||
		result.Status != "PASSED" || result.Submission.ID != w.Header().Get("Idempotency-Key") ||
		result.Report == nil || result.Report.ID != result.Submission.ID {
		t.Fatalf("created: %d %s", w.Code, w.Body)
	}
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, uploadRequest(t, "alice", "hw.zip", submissionID, []byte("bytes")))
	var problem web.Problem
	if w.Code != 503 || json.Unmarshal(w.Body.Bytes(), &problem) != nil ||
		problem.SubmissionID != submissionID || problem.Code != "analysis_unavailable" {
		t.Fatalf("partial failure: %d %s", w.Code, w.Body)
	}
	for _, tc := range []struct {
		method, path string
		status       int
		contains     string
	}{
		{"GET", base + "/" + submissionID, 200, "hw.zip"},
		{"GET", base + "/" + submissionID + "/report", 200, "FAILED"},
		{"POST", base + "/" + submissionID + "/analyze", 503, submissionID},
		{"GET", base + "/" + uuid.NewString(), 404, "missing"},
		{"GET", base + "/bad", 400, "invalid_input"},
		{"POST", base, 400, "invalid_input"},
		{"GET", "/api/v1/assignments/hw/reports", 200, `"failed":1`},
		{"GET", "/api/v1/assignments/absent/reports", 404, "missing"},
		{"GET", "/api/v1/assignments/bad%20id/reports", 400, "invalid_input"},
		{"GET", "/reports/" + submissionID, 200, "ВышBuild"},
		{"GET", "/openapi.yaml", 200, "/api/v1/submissions"},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
			if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.contains) {
				t.Fatalf("%d: %s", w.Code, w.Body)
			}
		})
	}
}
