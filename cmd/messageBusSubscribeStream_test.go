package cmd

import (
	"bytes"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/net/websocket"
)

func TestPrintStream(t *testing.T) {
	big := strings.Repeat("x", 100_000) // larger than any single read buffer
	var path string
	srv := httptest.NewServer(websocket.Handler(func(ws *websocket.Conn) {
		path = ws.Request().URL.Path
		_ = websocket.Message.Send(ws, `{"Name":"n","Properties":{"k":"v"}}`)
		_ = websocket.Message.Send(ws, `{"Name":"`+big+`"}`)
	}))
	defer srv.Close()

	var out bytes.Buffer
	err := printStream(strings.TrimPrefix(srv.URL, "http://")+"/", &out)
	if !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
	if path != "/v2/message_bus/stream" {
		t.Fatal(path)
	}
	want := "{\n  \"Name\": \"n\",\n  \"Properties\": {\n    \"k\": \"v\"\n  }\n}\n{\n  \"Name\": \"" + big + "\"\n}\n"
	if out.String() != want {
		t.Fatalf("got %.200q", out.String())
	}
}
