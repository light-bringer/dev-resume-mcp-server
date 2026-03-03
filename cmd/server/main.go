package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/light-bringer/dev-resume-mcp-server/internal/server"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	transport := flag.String("transport", "stdio", "transport to use: stdio, sse, http")
	port := flag.Int("port", 8080, "port for HTTP/SSE transport")
	flag.Parse()

	s := server.New()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	switch *transport {
	case "stdio":
		log.SetOutput(os.Stderr)
		log.Printf("Starting dev-resume-mcp-server on stdio")
		if err := s.Run(ctx, &mcp.StdioTransport{}); err != nil {
			log.Printf("Server exited: %v", err)
		}

	case "sse":
		addr := fmt.Sprintf(":%d", *port)
		handler := mcp.NewSSEHandler(func(_ *http.Request) *mcp.Server { return s }, nil)
		httpServer := &http.Server{Addr: addr, Handler: handler}
		log.Printf("Starting dev-resume-mcp-server on SSE at http://localhost%s", addr)
		go func() {
			<-ctx.Done()
			_ = httpServer.Shutdown(context.Background())
		}()
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server error: %v", err)
		}

	case "http":
		addr := fmt.Sprintf(":%d", *port)
		handler := mcp.NewStreamableHTTPHandler(func(_ *http.Request) *mcp.Server { return s }, nil)
		httpServer := &http.Server{Addr: addr, Handler: handler}
		log.Printf("Starting dev-resume-mcp-server on streamable HTTP at http://localhost%s", addr)
		go func() {
			<-ctx.Done()
			_ = httpServer.Shutdown(context.Background())
		}()
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server error: %v", err)
		}

	default:
		fmt.Fprintf(os.Stderr, "unknown transport %q; must be stdio, sse, or http\n", *transport)
		os.Exit(1)
	}
}
