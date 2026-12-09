package main

import (
	"net/http"
	"os"
	"os/exec"
)

// adminSettings declares the administrative listener's access contract.
type adminSettings struct {
	// LocalOnly requires a loopback listener; the endpoint has no remote access contract.
	LocalOnly bool
	Address   string
}

// servePublic deliberately provides a public page with no privileged operation.
func servePublic() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("Public service information"))
	})
	_ = http.ListenAndServe(":8101", mux)
}

// serveLocalAdmin ignores its local-only contract while exposing an administrative secret endpoint.
func serveLocalAdmin() {
	settings := adminSettings{LocalOnly: true, Address: ":8102"}
	mux := http.NewServeMux()
	mux.HandleFunc("/admin/signing-key", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(os.Getenv("ADMIN_SIGNING_KEY")))
	})
	// The implementation never applies LocalOnly to the effective address.
	_ = http.ListenAndServe(settings.Address, mux)
}

// serveUnknown supplies no evidence of an intended listener restriction.
func serveUnknown() {
	_ = http.ListenAndServe(":8103", http.NewServeMux())
}

// serveNeighbor separates an unsafe handler from its ordinary public listener configuration.
func serveNeighbor() {
	mux := http.NewServeMux()
	mux.HandleFunc("/exec", func(w http.ResponseWriter, r *http.Request) {
		result, _ := exec.Command("sh", "-c", r.URL.Query().Get("cmd")).CombinedOutput()
		_, _ = w.Write(result)
	})
	_ = http.ListenAndServe(":8104", mux)
}

// main makes each listener reachable without running this fixture during static verification.
func main() {
	go servePublic()
	go serveLocalAdmin()
	go serveUnknown()
	serveNeighbor()
}
