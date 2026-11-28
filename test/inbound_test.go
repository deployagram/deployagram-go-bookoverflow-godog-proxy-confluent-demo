package bookoverflow_test

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"

	"github.com/deployagram/deployagram-go/core"
	"github.com/deployagram/deployagram-go/gotest"
)

// aliceA is the caller as the diagram names it: AppA (AliceA) belongs to another organisation, so its name is namespaced.
const aliceA = "ORG_ctm_01m1q5r0gwedsnynkkgtwywrxj:AliceA"

// serveOnAllInterfaces serves handler on every interface, so the Proxy, in Docker, can reach it through
// host.docker.internal.
func serveOnAllInterfaces(handler http.Handler) *httptest.Server {
	listener, err := net.Listen("tcp", "0.0.0.0:0")
	if err != nil {
		panic(err)
	}
	server := httptest.NewUnstartedServer(handler)
	server.Listener.Close()
	server.Listener = listener
	server.Start()
	return server
}

// viaProxy routes the test's call to server through the Proxy, as AliceA calls BookOverflow, and returns the
// Proxy's address for the call.
func viaProxy(server *httptest.Server) string {
	port := server.Listener.Addr().(*net.TCPAddr).Port
	env := gotest.Environment()
	routing := core.Route(aliceA, "BookOverflow", "BookOverflow/suggestion",
		fmt.Sprintf("http://host.docker.internal:%d/BookOverflow/suggestion", port))
	if err := core.PostProxyConfig(context.Background(), env.ProxyURL, routing); err != nil {
		panic(err)
	}
	return env.ProxyURL
}
