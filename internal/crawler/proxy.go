package crawler

import (
	"io"
	"log/slog"
	"net"
	"net/http"
	"time"
)

const proxyHeaderTimeout = 10 * time.Second

type guardProxy struct {
	dialer    *net.Dialer
	transport *http.Transport
	server    *http.Server
	address   string
}

func startProxy() (*guardProxy, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	dialer := newGuardedDialer()
	proxy := &guardProxy{
		dialer:    dialer,
		transport: &http.Transport{DialContext: dialer.DialContext},
		address:   listener.Addr().String(),
	}
	proxy.server = &http.Server{Handler: proxy, ReadHeaderTimeout: proxyHeaderTimeout}
	go func() {
		if err := proxy.server.Serve(listener); err != nil && err != http.ErrServerClosed {
			slog.Error("browser proxy stopped", "error", err)
		}
	}()
	return proxy, nil
}

func (p *guardProxy) Close() {
	_ = p.server.Close()
	p.transport.CloseIdleConnections()
}

func (p *guardProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodConnect {
		p.tunnel(w, r)
		return
	}
	if !r.URL.IsAbs() {
		http.Error(w, "proxy requests only", http.StatusBadRequest)
		return
	}
	p.forward(w, r)
}

func (p *guardProxy) tunnel(w http.ResponseWriter, r *http.Request) {
	target, err := p.dialer.DialContext(r.Context(), "tcp", r.Host)
	if err != nil {
		http.Error(w, "address not reachable", http.StatusBadGateway)
		return
	}
	defer target.Close()

	browser, buffered, err := http.NewResponseController(w).Hijack()
	if err != nil {
		return
	}
	defer browser.Close()
	if _, err := browser.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n")); err != nil {
		return
	}

	done := make(chan struct{}, 2)
	go func() {
		_, _ = io.Copy(target, buffered)
		done <- struct{}{}
	}()
	go func() {
		_, _ = io.Copy(browser, target)
		done <- struct{}{}
	}()
	<-done
}

func (p *guardProxy) forward(w http.ResponseWriter, r *http.Request) {
	request := r.Clone(r.Context())
	request.RequestURI = ""
	request.Header.Del("Proxy-Connection")
	resp, err := p.transport.RoundTrip(request)
	if err != nil {
		http.Error(w, "address not reachable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	for name, values := range resp.Header {
		w.Header()[name] = values
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}
