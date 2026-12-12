package nex

import (
	"crypto/tls"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"

	"github.com/lxzan/gws"
)

type wsEventHandler struct {
	prudpServer *PRUDPServer
}

func (wseh *wsEventHandler) OnOpen(socket *gws.Conn) {}

func (wseh *wsEventHandler) OnClose(wsConn *gws.Conn, _ error) {
	// * Loop over all connections on all endpoints
	wseh.prudpServer.Endpoints.Each(func(streamid uint8, pep *PRUDPEndPoint) bool {
		connections := make([]*PRUDPConnection, 0)

		pep.Connections.Each(func(discriminator string, pc *PRUDPConnection) bool {
			if pc.Socket.Address == wsConn.RemoteAddr() {
				connections = append(connections, pc)
			}
			return false
		})

		// * We cannot modify a MutexMap while looping over it
		// * since the mutex is locked. We first need to grab
		// * the entries we want to delete, and then loop over
		// * them here to actually clean them up
		for _, connection := range connections {
			pep.CleanupConnection(connection) // * "removed" event is dispatched here
		}
		return false
	})
}

func (wseh *wsEventHandler) OnPing(socket *gws.Conn, payload []byte) {
	_ = socket.WritePong(nil)
}

func (wseh *wsEventHandler) OnPong(socket *gws.Conn, payload []byte) {}

func (wseh *wsEventHandler) OnMessage(socket *gws.Conn, message *gws.Message) {
	defer message.Close()

	// * Create a COPY of the underlying *bytes.Buffer bytes.
	// * If this is not done, then the byte slice sometimes
	// * gets modified in unexpected places
	packetData := append([]byte(nil), message.Bytes()...)
	err := wseh.prudpServer.handleSocketMessage(packetData, socket.RemoteAddr(), socket)
	if err != nil {
		logger.Error(err.Error())
	}
}

// WebSocketServer wraps a WebSocket server to create an easier API to consume
type WebSocketServer struct {
	mux         *http.ServeMux
	upgrader    *gws.Upgrader
	prudpServer *PRUDPServer
}

func (ws *WebSocketServer) init() {
	handler := &wsEventHandler{
		prudpServer: ws.prudpServer,
	}
	baseOption := func() *gws.ServerOption {
		return &gws.ServerOption{
			ParallelEnabled: true,         // * Parallel message processing
			Recovery:        gws.Recovery, // * Exception recovery
			ReadBufferSize:  64000,
			WriteBufferSize: 64000,
		}
	}

	// [SmashNet] Switch NEX clients open the WebSocket with "Sec-WebSocket-Protocol: NEX"
	// and, per RFC 6455, drop the connection if the server doesn't echo it back.
	// Use a NEX-negotiating upgrader when the client asks for it, a plain one otherwise.
	nexOption := baseOption()
	nexOption.SubProtocols = []string{"NEX"}
	ws.upgrader = gws.NewUpgrader(handler, baseOption())
	nexUpgrader := gws.NewUpgrader(handler, nexOption)

	ws.mux = http.NewServeMux()
	ws.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		protocols := r.Header.Get("Sec-WebSocket-Protocol")
		WebSocketLog("Conexión HTTP %s %s desde %s (Host=%q, Upgrade=%q, Protocol=%q)",
			r.Method, r.URL.Path, r.RemoteAddr, r.Host, r.Header.Get("Upgrade"), protocols)

		// [SmashNet] Plain HTTPS requests (other Nintendo services redirected to this IP)
		// are not WebSockets: let the application answer them.
		if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
			NonWebSocketHandler(w, r)
			return
		}

		upgrader := ws.upgrader
		if strings.Contains(protocols, "NEX") {
			upgrader = nexUpgrader
		}

		socket, err := upgrader.Upgrade(w, r)
		if err != nil {
			WebSocketLog("WebSocket rechazado (%s): %v", r.RemoteAddr, err)
			return
		}
		WebSocketLog("WebSocket abierto con %s", r.RemoteAddr)

		go func() {
			socket.ReadLoop() // * Blocking prevents the context from being GC
		}()
	})
}

// WebSocketLog is called for WebSocket/TLS events. [SmashNet] Replace it to route the
// messages to the application log.
var WebSocketLog = func(format string, args ...any) {
	logger.Info(fmt.Sprintf(format, args...))
}

// NonWebSocketHandler answers HTTPS requests that aren't WebSocket upgrades.
// [SmashNet] Replace it to serve or log other services.
var NonWebSocketHandler = func(w http.ResponseWriter, r *http.Request) {
	http.NotFound(w, r)
}

type wsErrorWriter struct{}

func (wsErrorWriter) Write(p []byte) (int, error) {
	WebSocketLog("%s", strings.TrimSpace(string(p)))
	return len(p), nil
}

func (ws *WebSocketServer) listen(port int) {
	ws.init()

	err := http.ListenAndServe(fmt.Sprintf(":%d", port), ws.mux)
	if err != nil {
		panic(err)
	}
}

func (ws *WebSocketServer) listenSecure(port int, certFile, keyFile string) {
	ws.init()

	server := &http.Server{
		Addr:     fmt.Sprintf(":%d", port),
		Handler:  ws.mux,
		ErrorLog: log.New(wsErrorWriter{}, "", 0), // * TLS handshake errors, etc.
		// * NEX speaks HTTP/1.1 WebSocket; never negotiate h2 (it breaks the Upgrade)
		TLSNextProto: map[string]func(*http.Server, *tls.Conn, http.Handler){},
		ConnState: func(c net.Conn, state http.ConnState) {
			if state == http.StateNew {
				WebSocketLog("Nueva conexión TCP desde %s", c.RemoteAddr())
			}
		},
	}

	err := server.ListenAndServeTLS(certFile, keyFile)
	if err != nil {
		panic(err)
	}
}
