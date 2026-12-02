package httpcorrelation_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	correlation "github.com/faustbrian/go-correlation"
	httpcorrelation "github.com/faustbrian/go-correlation/http"
)

// FuzzInboundHeaders supplies arbitrary correlation/request header strings to
// RejectInvalid middleware with no trust callback. The oracle allows only 200 or
// 400, not peer authentication, a real HTTP parser or response-header sanitation.
func FuzzInboundHeaders(fuzz *testing.F) {
	fuzz.Add("flow", "request")
	fuzz.Add("bad value", "control\n")
	fuzz.Fuzz(func(t *testing.T, correlationValue, requestValue string) {
		factory, err := correlation.NewFactory(correlation.FactoryOptions{})
		if err != nil {
			t.Fatal(err)
		}
		middleware, err := httpcorrelation.New(factory, httpcorrelation.Options{Invalid: httpcorrelation.RejectInvalid})
		if err != nil {
			t.Fatal(err)
		}
		request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
		request.Header[httpcorrelation.CorrelationHeader] = []string{correlationValue}
		request.Header[httpcorrelation.RequestHeader] = []string{requestValue}
		response := httptest.NewRecorder()
		middleware.Wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).ServeHTTP(response, request)
		if response.Code != http.StatusOK && response.Code != http.StatusBadRequest {
			t.Fatalf("unexpected status %d", response.Code)
		}
	})
}
