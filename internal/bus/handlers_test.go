package bus

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/keepdevops/cofiswarm-observer-sdk/pkg/servicecomponent"
)

func TestInfoReportsAvailableServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	defer srv.Close()
	t.Setenv("COFISWARM_VLLM_SERVER_URL", srv.URL)

	reply, err := Routes("vllm")[SubjInfo](nil)
	if err != nil {
		t.Fatal(err)
	}
	info := reply.(InfoReply)
	if info.Engine != "vllm" || !info.Available || info.Server != srv.URL || info.Error != "" {
		t.Errorf("info = %+v, want engine=vllm available=true server=%s", info, srv.URL)
	}
	if info.SchemaVersion != servicecomponent.SchemaVersion {
		t.Errorf("schema_version = %q", info.SchemaVersion)
	}
}

func TestInfoUnavailableWhenServerDown(t *testing.T) {
	t.Setenv("COFISWARM_VLLM_SERVER_URL", "http://127.0.0.1:1") // nothing listening
	reply, _ := Routes("vllm")[SubjInfo](nil)
	if info := reply.(InfoReply); info.Available || info.Error == "" {
		t.Errorf("an unreachable vllm server must report available=false with a reason: %+v", info)
	}
}

func TestServerURLFromInferPort(t *testing.T) {
	t.Setenv("COFISWARM_VLLM_SERVER_URL", "")
	t.Setenv("COFISWARM_INFER_PORT", "9999")
	if got := Info("vllm").Server; got != "http://127.0.0.1:9999" {
		t.Errorf("server = %s", got)
	}
}

func TestHealthIsProcessLiveness(t *testing.T) {
	reply, err := Routes("vllm")[SubjHealth](nil)
	if err != nil {
		t.Fatal(err)
	}
	if h := reply.(healthReply); !h.OK || h.Status != "ok" {
		t.Errorf("health = %+v", h)
	}
}
