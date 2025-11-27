package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"time"
)

type CacheEntry struct {
	Body        []byte      `json:"body"`
	Headers     http.Header `json:"headers"`
	StatusCode  int         `json:"status_code"`
	CachedAt    time.Time   `json:"cached_at"`
	ContentType string      `json:"content_type"`
}

type Cache struct {
	mu    sync.RWMutex
	store map[string]*CacheEntry
}

func NewCache() *Cache {
	return &Cache{
		store: make(map[string]*CacheEntry),
	}
}

func (c *Cache) Get(key string) (*CacheEntry, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	entry, exists := c.store[key]
	if !exists {
		return nil, false
	}
	return entry, true
}

func (c *Cache) Set(key string, entry *CacheEntry) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	c.store[key] = entry
}

func (c *Cache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	c.store = make(map[string]*CacheEntry)
}

func (c *Cache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	return len(c.store)
}

type CachingProxy struct {
	origin *url.URL
	cache  *Cache
	proxy  *httputil.ReverseProxy
}

func NewCachingProxy(origin string) (*CachingProxy, error) {
	originURL, err := url.Parse(origin)
	if err != nil {
		return nil, fmt.Errorf("invalid origin URL: %w", err)
	}

	proxy := &CachingProxy{
		origin: originURL,
		cache:  NewCache(),
	}

	proxy.proxy = &httputil.ReverseProxy{
		Director: func(req *http.Request) {
			req.URL.Scheme = proxy.origin.Scheme
			req.URL.Host = proxy.origin.Host
			req.Host = proxy.origin.Host
			req.Header.Set("X-Forwarded-Host", req.Header.Get("Host"))
		},
		ModifyResponse: proxy.modifyResponse,
	}

	return proxy, nil
}

func (p *CachingProxy) generateCacheKey(r *http.Request) string {
	return r.Method + ":" + r.URL.String()
}

func (p *CachingProxy) modifyResponse(resp *http.Response) error {

	if resp.Request.Method != http.MethodGet || resp.StatusCode >= 400 {
		return nil
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	cacheEntry := &CacheEntry{
		Body:        body,
		Headers:     resp.Header.Clone(),
		StatusCode:  resp.StatusCode,
		CachedAt:    time.Now(),
		ContentType: resp.Header.Get("Content-Type"),
	}

	cacheKey := p.generateCacheKey(resp.Request)
	p.cache.Set(cacheKey, cacheEntry)

	resp.Body = io.NopCloser(bytes.NewBuffer(body))
	resp.Header.Set("X-Cache", "MISS")

	return nil
}

func (p *CachingProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	log.Printf("Received request: %s %s", r.Method, r.URL.Path)

	if r.Method == http.MethodGet {
		cacheKey := p.generateCacheKey(r)
		if cached, exists := p.cache.Get(cacheKey); exists {
			log.Printf("Cache HIT for: %s", r.URL.Path)
			
			for key, values := range cached.Headers {
				for _, value := range values {
					w.Header().Add(key, value)
				}
			}
			w.Header().Set("X-Cache", "HIT")
			w.Header().Set("X-Cache-Age", time.Since(cached.CachedAt).String())
			
			w.WriteHeader(cached.StatusCode)
			w.Write(cached.Body)
			return
		}
		log.Printf("Cache MISS for: %s", r.URL.Path)
	}

	p.proxy.ServeHTTP(w, r)
}

func (p *CachingProxy) ClearCache() {
	p.cache.Clear()
	log.Printf("Cache cleared. Total entries: %d", p.cache.Size())
}


func (p *CachingProxy) CacheStats() int {
	return p.cache.Size()
}

type Command interface {
	Execute() error
}

type StartServerCommand struct {
	port   int
	origin string
}

func (c *StartServerCommand) Execute() error {
	proxy, err := NewCachingProxy(c.origin)
	if err != nil {
		return fmt.Errorf("failed to create proxy: %w", err)
	}

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", c.port),
		Handler: proxy,
	}

	log.Printf("Starting caching proxy server on port %d", c.port)
	log.Printf("Proxying requests to: %s", c.origin)
	log.Printf("Cache entries: %d", proxy.CacheStats())

	return server.ListenAndServe()
}

type ClearCacheCommand struct{}

func (c *ClearCacheCommand) Execute() error {
	log.Println("Cache clearing would be implemented here")
	log.Println("This would typically connect to a running proxy instance")
	return nil
}

func main() {
	var (
		port       int
		origin     string
		clearCache bool
	)

	flag.IntVar(&port, "port", 0, "Port for the caching proxy server")
	flag.StringVar(&origin, "origin", "", "Origin server URL")
	flag.BoolVar(&clearCache, "clear-cache", false, "Clear the cache")
	flag.Parse()

	var command Command

	switch {
	case clearCache:
		command = &ClearCacheCommand{}
	case port != 0 && origin != "":
		command = &StartServerCommand{port: port, origin: origin}
	default:
		log.Fatal("Usage: caching-proxy --port <port> --origin <url> OR caching-proxy --clear-cache")
	}

	if err := command.Execute(); err != nil {
		log.Fatal(err)
	}
}