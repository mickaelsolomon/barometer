// opens public pages once each and keeps what they answer: list.json -> ../out/deck
package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha1"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

type Q struct {
	ID, U, B, H string
	Pass        int
	Max         int
}

const agent = "Mozilla/5.0 (compatible; Quarterdeck/1.0)"

var jar, _ = cookiejar.New(nil)
var client = &http.Client{Jar: jar, Timeout: 60 * time.Second}
var old = &http.Client{Timeout: 60 * time.Second, Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, TLSNextProto: map[string]func(string, *tls.Conn) http.RoundTripper{}}} // for a site that drops the newer protocol

func do(m, u, body, ty, ua string) (int, []byte, http.Header, error) {
	var in io.Reader
	if body != "" {
		in = strings.NewReader(body)
	}
	r, e := http.NewRequest(m, u, in)
	if e != nil {
		return 0, nil, nil, e
	}
	r.Header.Set("User-Agent", ua)
	r.Header.Set("Accept", "*/*")
	r.Header.Set("Accept-Language", "en-US,en;q=0.9")
	if ty != "" {
		r.Header.Set("Content-Type", ty)
	}
	c := client
	if strings.Contains(u, "stlouisfed") {
		c = old
	}
	s, e := c.Do(r)
	if e != nil {
		return 0, nil, nil, e
	}
	defer s.Body.Close()
	b, e := io.ReadAll(io.LimitReader(s.Body, 60<<20))
	return s.StatusCode, b, s.Header, e
}

var hid = regexp.MustCompile(`name="(csrfToken|sessionId)"[^>]*value="([^"]*)"`)

func crumb() string {
	c, b, _, e := do("GET", "https://fc.yahoo.com/", "", "", agent)
	fmt.Println("fc.yahoo.com", c, len(b), e)
	u, _ := url.Parse("https://query1.finance.yahoo.com/")
	for _, k := range jar.Cookies(u) {
		fmt.Println("  cookie", k.Name, len(k.Value))
	}
	for _, h := range []string{"query1", "query2"} {
		c, b, _, e = do("GET", "https://"+h+".finance.yahoo.com/v1/test/getcrumb", "", "", agent)
		fmt.Println("getcrumb", h, c, len(b), e)
		if c == 200 && len(b) > 0 && len(b) < 40 && !strings.Contains(string(b), "<") {
			return string(b)
		}
		fmt.Printf("  said %.160q\n", b)
	}
	c, b, h, e := do("GET", "https://guce.yahoo.com/consent", "", "", agent)
	fmt.Println("consent", c, len(b), h.Get("Content-Type"), e, len(hid.FindAll(b, -1)))
	f := url.Values{"reject": {"reject"}, "consentUUID": {"default"}, "originalDoneUrl": {"https://finance.yahoo.com/"}, "namespace": {"yahoo"}}
	for _, m := range hid.FindAllStringSubmatch(string(b), -1) {
		f.Set(m[1], html.UnescapeString(m[2]))
	}
	if id := f.Get("sessionId"); id != "" {
		c, b, _, e = do("POST", "https://consent.yahoo.com/v2/collectConsent?sessionId="+id, f.Encode(), "application/x-www-form-urlencoded", agent)
		fmt.Println("collect", c, len(b), e)
		c, b, _, e = do("GET", "https://guce.yahoo.com/copyConsent?sessionId="+id, "", "", agent)
		fmt.Println("copy", c, len(b), e)
		c, b, _, e = do("GET", "https://query2.finance.yahoo.com/v1/test/getcrumb", "", "", agent)
		fmt.Println("getcrumb after", c, len(b), e)
		if c == 200 && len(b) < 40 {
			return string(b)
		}
	}
	return ""
}
func main() {
	var L []Q
	b, _ := os.ReadFile("list.json")
	if e := json.Unmarshal(b, &L); e != nil {
		fmt.Println(e)
		return
	}
	out := "../out/deck/"
	os.MkdirAll(out, 0o755)
	cr := ""
	for _, q := range L {
		if q.Pass > 0 {
			cr = crumb()
			fmt.Println("pass:", len(cr) > 0)
			break
		}
	}
	by := map[string][]Q{}
	var hosts []string
	for _, q := range L {
		u, e := url.Parse(q.U)
		if e != nil {
			fmt.Println(q.ID, e)
			continue
		}
		if by[u.Host] == nil {
			hosts = append(hosts, u.Host)
		}
		by[u.Host] = append(by[u.Host], q)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	sem := make(chan bool, 12)
	for _, h := range hosts {
		h := h
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i, q := range by[h] {
				if i > 0 {
					d := 350 * time.Millisecond
					if strings.Contains(h, "coingecko") || strings.Contains(h, "openfigi") || strings.Contains(h, "oecd") || strings.Contains(h, "news.google") {
						d = 3 * time.Second
					}
					time.Sleep(d)
				}
				sem <- true
				u, m, ty := q.U, "GET", ""
				if q.B != "" {
					m, ty = "POST", "application/json"
					if q.B[0] != '{' && q.B[0] != '[' {
						ty = "application/x-www-form-urlencoded"
					}
				}
				if q.Pass > 0 {
					j := "?"
					if strings.Contains(u, "?") {
						j = "&"
					}
					u += j + "crumb=" + url.QueryEscape(cr)
				}
				ua := agent
				if strings.HasSuffix(h, "sec.gov") {
					ua = "Barometer/3.0 mickaelsolomon@users.noreply.github.com"
				}
				t := time.Now()
				c, b, hd, e := do(m, u, q.B, ty, ua)
				ms := time.Since(t).Milliseconds()
				<-sem
				said := ""
				if c != 200 {
					said = fmt.Sprintf(" said %.200q", b)
				}
				full := len(b)
				if q.Max > 0 && len(b) > q.Max {
					b = b[:q.Max]
				}
				var z bytes.Buffer
				w, _ := gzip.NewWriterLevel(&z, 9)
				w.Write(b)
				w.Close()
				mu.Lock()
				fmt.Printf("%-22s %d %6dms %9d %8d %x %.60s cors=%q %v%s\n", q.ID, c, ms, full, z.Len(), sha1.Sum(b), hd.Get("Content-Type"), hd.Get("Access-Control-Allow-Origin"), e, said)
				mu.Unlock()
				if c == 200 {
					os.WriteFile(out+q.ID+".gz", z.Bytes(), 0o644)
				}
			}
		}()
	}
	wg.Wait()
}
