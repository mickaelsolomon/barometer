package main

import (
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

func main() {
	os.MkdirAll("../out/deck", 0o755)
	h2 := &http.Client{Timeout: 14 * time.Second}
	h1 := &http.Client{Timeout: 14 * time.Second, Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, TLSNextProto: map[string]func(string, *tls.Conn) http.RoundTripper{}}}
	U := "https://fred.stlouisfed.org/graph/fredgraph.csv?id=DGS10,DGS2,BAMLH0A0HYM2&cosd=2026-06-01"
	for _, q := range []struct {
		n, ua string
		c     *http.Client
	}{{"go h2 own name", "Go-http-client/2.0", h2}, {"go h1 own name", "Go-http-client/1.1", h1}, {"go h2 +address", "Mozilla/5.0 (compatible; Quarterdeck/1.0; +https://github.com/mickaelsolomon/barometer)", h2}, {"go h1 +address", "Mozilla/5.0 (compatible; Quarterdeck/1.0; +https://github.com/mickaelsolomon/barometer)", h1}, {"go h2 plain", "Quarterdeck/1.0", h2}, {"go h1 plain", "Quarterdeck/1.0", h1}} {
		r, _ := http.NewRequest("GET", U, nil)
		r.Header.Set("User-Agent", q.ua)
		t := time.Now()
		s, e := q.c.Do(r)
		if e != nil {
			fmt.Println(q.n, e, time.Since(t).Milliseconds())
			continue
		}
		b, e := io.ReadAll(s.Body)
		s.Body.Close()
		fmt.Printf("%s %d %d bytes %v %dms %.60q\n", q.n, s.StatusCode, len(b), e, time.Since(t).Milliseconds(), b)
	}
}
