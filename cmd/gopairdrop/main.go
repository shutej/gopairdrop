package main

import (
	"encoding/base64"
	"flag"
	"fmt"
	"log/slog"
	"math"
	"os"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/gopairdrop/gopairdrop/internal/pairdrop"
	"github.com/gopairdrop/gopairdrop/internal/pairdrop/transfer"
	"github.com/gopairdrop/gopairdrop/internal/tui"
)

func main() {
	flagName := flag.String("name", "", "display name to use on the network")
	flagRoom := flag.String("room", "", "public room code to join on startup (5 characters)")
	flag.Parse()

	logLevel := slog.LevelWarn
	logDest := os.Stderr
	if os.Getenv("GOPAIRDROP_DEBUG") != "" {
		logLevel = slog.LevelDebug
		if logFile := os.Getenv("GOPAIRDROP_LOGFILE"); logFile != "" {
			if f, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644); err == nil {
				logDest = f
				defer func() { _ = f.Close() }()
			}
		}
	}
	logger := slog.New(slog.NewTextHandler(logDest, &slog.HandlerOptions{
		Level: logLevel,
	}))

	// Initialize paired device persistence.
	storePath, err := pairdrop.DefaultStorePath()
	if err != nil {
		logger.Warn("failed to determine config path, paired devices disabled", "error", err)
	}
	var store pairdrop.PairedDeviceStore
	if storePath != "" {
		store = pairdrop.NewJSONPairedDeviceStore(storePath)
	}

	events := pairdrop.DefaultEventsFunc()
	client := pairdrop.NewClient(pairdrop.DefaultServer, events, logger)

	app := tui.NewApp()
	app.SetLogger(logger)
	app.SetConnectionStatus(tui.StatusConnecting)
	app.PairingURLFunc = pairdrop.DefaultServer.PairingURL
	app.RoomURLFunc = pairdrop.DefaultServer.RoomURL

	// Set initial paired device state before the TUI starts.
	if store != nil {
		if secrets, err := store.Secrets(); err == nil {
			app.SetHasPairedDevices(len(secrets) > 0)
		}
	}

	wireAppCallbacks(app, client, store, logger)

	if err := client.Connect(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to connect: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	go bridgeEvents(app, client, store, logger, *flagName, *flagRoom)

	p := tea.NewProgram(app)
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// wireAppCallbacks sets callbacks on the App that call the PairDrop protocol.
// Transfer-related callbacks (OnSendFiles, OnSendText, OnAcceptTransfer,
// OnRejectTransfer) are wired in bridgeEvents where the PeerManager and
// TransferManager are available.
func wireAppCallbacks(app *tui.App, client *pairdrop.Client, store pairdrop.PairedDeviceStore, logger *slog.Logger) {
	app.OnCreateRoom = func() {
		if err := client.CreatePublicRoom(); err != nil {
			logger.Warn("failed to create public room", "error", err)
			app.AddMessage(tui.RoleError, "Failed to create room: %v", err)
		}
	}
	app.OnJoinRoom = func(roomCode string) {
		if err := client.JoinPublicRoom(roomCode); err != nil {
			logger.Warn("failed to join public room", "error", err)
			app.AddMessage(tui.RoleError, "Failed to join room: %v", err)
		}
	}
	app.OnLeaveRoom = func() {
		if err := client.LeavePublicRoom(); err != nil {
			logger.Warn("failed to leave public room", "error", err)
		}
	}
	app.OnPairInitiate = func() {
		if err := client.PairDeviceInitiate(); err != nil {
			logger.Warn("failed to initiate pairing", "error", err)
			app.AddMessage(tui.RoleError, "Failed to initiate pairing: %v", err)
		}
	}
	app.OnPairJoin = func(pairKey string) {
		if err := client.PairDeviceJoin(pairKey); err != nil {
			logger.Warn("failed to join pairing", "error", err)
			app.AddMessage(tui.RoleError, "Failed to join pairing: %v", err)
		}
	}
	app.OnPairCancel = func(pairKey string) {
		if err := client.PairDeviceCancel(pairKey); err != nil {
			logger.Warn("failed to cancel pairing", "error", err)
		}
	}
	app.OnUnpairDevice = func(roomSecret string) {
		if store != nil {
			if err := store.Remove(roomSecret); err != nil {
				logger.Warn("failed to remove paired device", "error", err)
			}
			if secrets, err := store.Secrets(); err == nil {
				app.Send(tui.HasPairedDevicesMsg{Has: len(secrets) > 0})
			}
		}
		if err := client.SendRoomSecretsDeleted([]string{roomSecret}); err != nil {
			logger.Warn("failed to send room-secrets-deleted", "error", err)
		}
	}
	app.OnToggleAutoAccept = func(roomSecret string, enabled bool) {
		if store != nil {
			if err := store.SetAutoAccept(roomSecret, enabled); err != nil {
				logger.Warn("failed to update auto-accept", "error", err)
			}
		}
	}
	app.OnLoadPairedDevices = func() []tui.PairedDevice {
		if store == nil {
			return nil
		}
		devices, err := store.Load()
		if err != nil {
			logger.Warn("failed to load paired devices", "error", err)
			return nil
		}
		return devices
	}
	// OnChangeDisplayName is set later in bridgeEvents where pm and tm are available.
	// It needs to send to peers over WebRTC, not just to the server.
}

// transferState tracks the active transfer context across goroutines.
type transferState struct {
	mu       sync.Mutex
	peerID   string
	peerName string
	files    []tui.FileInfo
	dir      tui.TransferDirection
}

func (ts *transferState) set(peerID, peerName string, files []tui.FileInfo, dir tui.TransferDirection) {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	ts.peerID = peerID
	ts.peerName = peerName
	ts.files = files
	ts.dir = dir
}

func (ts *transferState) get() (string, string, []tui.FileInfo, tui.TransferDirection) {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	var files []tui.FileInfo
	if ts.files != nil {
		files = make([]tui.FileInfo, len(ts.files))
		copy(files, ts.files)
	}
	return ts.peerID, ts.peerName, files, ts.dir
}

func (ts *transferState) clear() {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	ts.peerID = ""
	ts.peerName = ""
	ts.files = nil
	ts.dir = tui.DirUnknown
}

// reconnectBackoff returns the delay before the next reconnection attempt.
// It uses exponential backoff: 1s, 2s, 4s, 8s, 16s, capped at 30s.
func reconnectBackoff(attempt int) time.Duration {
	const (
		baseDelay = 1 * time.Second
		maxDelay  = 30 * time.Second
	)
	delay := time.Duration(float64(baseDelay) * math.Pow(2, float64(attempt)))
	if delay > maxDelay {
		delay = maxDelay
	}
	return delay
}

func bridgeEvents(app *tui.App, client *pairdrop.Client, store pairdrop.PairedDeviceStore, logger *slog.Logger, flagName, flagRoom string) {
	tm := transfer.NewTransferManager(logger)

	// Resolve the download directory for received files.
	downloadDir, err := transfer.DefaultDownloadDir()
	if err != nil {
		logger.Warn("failed to determine download directory, using current directory", "error", err)
		downloadDir = "."
	}
	tm.SetSaveDir(downloadDir)

	active := &transferState{}

	// Track peer names so we can label paired devices and resolve display
	// names without touching the TUI's peer list (which lives on a different
	// goroutine). Access is protected by peerNamesMu because resolveName may
	// be called from the TUI goroutine (via OnSendFiles) while the bridge
	// goroutine mutates the map.
	var peerNamesMu sync.RWMutex
	peerNames := make(map[string]pairdrop.PeerName)

	// Track our own display name so we can send it to newly connected peers,
	// matching the reference PairDrop client's _onPeerConnected behavior.
	// Protected by selfDNMu because it is read from WebRTC goroutines
	// (OnPeerConnected) and written from the event-loop goroutine.
	var selfDNMu sync.RWMutex
	var selfDisplayName string
	resolveName := func(peerID string) string {
		peerNamesMu.RLock()
		defer peerNamesMu.RUnlock()
		if n, ok := peerNames[peerID]; ok {
			return n.DisplayName
		}
		return "A peer"
	}

	// Create PeerManager with all callbacks set upfront to avoid data races.
	// These callbacks are immutable once the PeerManager is constructed.
	// Declare pm first so the OnPeerConnected closure can capture it.
	var pm *pairdrop.PeerManager
	pm = pairdrop.NewPeerManager(client, logger, pairdrop.PeerCallbacks{
		OnDataReceived: func(peerID string, data []byte, isString bool) {
			tm.HandleDataMessage(peerID, data, isString)
		},
		// When a WebRTC data channel opens to a new peer, send our current
		// display name. This matches the reference PairDrop client's
		// _onPeerConnected → _notifyPeerDisplayNameChanged behavior and
		// ensures peers that join after a rename see the updated name.
		OnPeerConnected: func(peerID string) {
			selfDNMu.RLock()
			dn := selfDisplayName
			selfDNMu.RUnlock()
			if dn == "" {
				return
			}
			conn := pm.GetPeerConn(peerID)
			if conn == nil {
				return
			}
			tm.SetConnection(conn)
			if err := tm.SendDisplayName(dn); err != nil {
				logger.Warn("failed to send display name to new peer", "peer", peerID, "error", err)
			}
		},
	})
	defer pm.Close()

	// Wire progress callback to send TUI messages.
	// This is the single source of truth for progress — it fires from the
	// TransferManager as bytes are actually sent/received over the data
	// channel, for both send and receive transfers.
	tm.SetProgressCallback(func(peerID string, fileIndex, fileTotal int, fileName string, progress float64, bytesDone, totalSize, fileBytesDone, fileTotalSize int64) {
		app.Send(tui.TransferProgressMsg{
			PeerID:        peerID,
			FileIndex:     fileIndex,
			FileTotal:     fileTotal,
			FileName:      fileName,
			Progress:      progress,
			BytesDone:     bytesDone,
			TotalSize:     totalSize,
			FileBytesDone: fileBytesDone,
			FileTotalSize: fileTotalSize,
		})
	})

	// Wire data-channel transfer callbacks. These replace the WebSocket event
	// cases that were previously in runEventLoop — with wsFallback=false on
	// pairdrop.net, the server drops all relay messages except "signal", so
	// transfer control messages now arrive via the WebRTC data channel.
	tm.SetRequestCallback(func(peerID string, req pairdrop.Request) {
		files := make([]tui.FileInfo, len(req.Header))
		for i, h := range req.Header {
			files[i] = tui.FileInfo{
				Name: h.Name,
				MIME: h.MIME,
				Size: h.Size,
			}
		}
		peerName := resolveName(peerID)
		active.set(peerID, peerName, files, tui.DirRecv)
		app.Send(tui.TransferRequestMsg{
			PeerID:    peerID,
			PeerName:  peerName,
			Files:     files,
			TotalSize: req.TotalSize,
		})
	})

	tm.SetFilesTransferResponseCallback(func(peerID string, resp pairdrop.FilesTransferResponse) {
		if resp.Accepted {
			activePeerID, _, _, _ := active.get()
			if activePeerID != "" {
				go func() {
					if err := tm.SendNextFile(activePeerID); err != nil {
						logger.Warn("failed to send file", "error", err)
						app.Send(tui.TransferFailedMsg{
							PeerID: activePeerID,
							Error:  err.Error(),
						})
					}
				}()
			}
		} else {
			activePeerID, _, _, _ := active.get()
			app.Send(tui.TransferFailedMsg{
				PeerID: activePeerID,
				Error:  "Transfer rejected: " + resp.Reason,
			})
			active.clear()
		}
	})

	tm.SetTextCallback(func(peerID string, text pairdrop.Text) {
		decoded, err := base64.StdEncoding.DecodeString(text.Text)
		if err != nil {
			logger.Warn("failed to decode text message", "error", err)
			return
		}
		app.Send(tui.TextReceivedMsg{
			PeerID:   peerID,
			PeerName: resolveName(peerID),
			Text:     string(decoded),
		})
	})

	tm.SetDisplayNameChangedCallback(func(peerID string, displayName string) {
		// Update the local peer name cache.
		peerNamesMu.Lock()
		if n, ok := peerNames[peerID]; ok {
			n.DisplayName = displayName
			peerNames[peerID] = n
		}
		peerNamesMu.Unlock()
		// Update the TUI peer list.
		app.Send(tui.PeerDisplayNameChangedMsg{
			PeerID:      peerID,
			DisplayName: displayName,
		})
	})

	tm.SetMessageTransferCompleteCallback(func(peerID string) {
		activePeerID, peerName, files, dir := active.get()
		app.Send(tui.TransferCompleteMsg{
			PeerID:    activePeerID,
			PeerName:  peerName,
			Direction: dir,
			Files:     files,
			SaveDir:   tm.SaveDir(),
		})
		tm.ClearRecvPeer(activePeerID)
		active.clear()
	})

	// Fire sender-side completion when all files have been sent and the
	// message-transfer-complete message has been delivered to the remote peer.
	tm.SetSendCompleteCallback(func(peerID string) {
		activePeerID, peerName, files, dir := active.get()
		app.Send(tui.TransferCompleteMsg{
			PeerID:    activePeerID,
			PeerName:  peerName,
			Direction: dir,
			Files:     files,
			SaveDir:   tm.SaveDir(),
		})
		active.clear()
	})

	// Wire transfer callbacks that require TransferManager.
	app.OnSendFiles = func(peerID string, paths []string) {
		conn := pm.GetPeerConn(peerID)
		if conn == nil {
			logger.Warn("no WebRTC connection to peer", "peer", peerID)
			app.AddMessage(tui.RoleError, "No connection to peer")
			return
		}
		tm.SetConnection(conn)

		// Build file info for tracking.
		files := make([]tui.FileInfo, len(paths))
		for i, p := range paths {
			info, err := os.Stat(p)
			if err != nil {
				files[i] = tui.FileInfo{Name: p}
			} else {
				files[i] = tui.FileInfo{Name: info.Name(), Size: info.Size()}
			}
		}

		peerName := resolveName(peerID)
		active.set(peerID, peerName, files, tui.DirSend)

		if err := tm.SendFiles(peerID, paths); err != nil {
			logger.Warn("failed to send files", "error", err)
			app.AddMessage(tui.RoleError, "Failed to send files: %v", err)
			active.clear()
			return
		}
		logger.Info("file transfer request sent", "peer", peerID, "files", len(paths))
	}

	app.OnAcceptTransfer = func(peerID string) {
		// Set the data channel connection so AcceptTransfer can send
		// the files-transfer-response via WebRTC.
		conn := pm.GetPeerConn(peerID)
		if conn == nil {
			logger.Warn("no WebRTC connection to peer", "peer", peerID)
			app.AddMessage(tui.RoleError, "No connection to peer")
			return
		}
		tm.SetConnection(conn)

		// Tell the transfer manager about the incoming transfer size so
		// it can report meaningful progress.
		_, _, files, _ := active.get()
		var totalSize int64
		for _, f := range files {
			totalSize += f.Size
		}
		tm.SetRecvMeta(peerID, totalSize, len(files))

		if err := tm.AcceptTransfer(peerID); err != nil {
			logger.Warn("failed to accept transfer", "error", err)
			app.AddMessage(tui.RoleError, "Failed to accept transfer: %v", err)
		}
	}

	app.OnRejectTransfer = func(peerID string) {
		// Set the data channel connection so RejectTransfer can send
		// the files-transfer-response via WebRTC.
		conn := pm.GetPeerConn(peerID)
		if conn != nil {
			tm.SetConnection(conn)
		}
		if err := tm.RejectTransfer(peerID, ""); err != nil {
			logger.Warn("failed to reject transfer", "error", err)
		}
		active.clear()
	}

	app.OnCancelTransfer = func(peerID string) {
		if peerID == "" {
			peerID, _, _, _ = active.get()
		}
		tm.CancelTransfer(peerID)
		active.clear()
		app.Send(tui.TransferFailedMsg{
			PeerID: peerID,
			Error:  "Transfer canceled",
		})
	}

	app.OnSendText = func(peerID string, text string) {
		conn := pm.GetPeerConn(peerID)
		if conn == nil {
			logger.Warn("no WebRTC connection to peer for text", "peer", peerID)
			app.AddMessage(tui.RoleError, "No connection to peer")
			return
		}
		tm.SetConnection(conn)
		if err := tm.SendText(peerID, text); err != nil {
			logger.Warn("failed to send text", "error", err)
			app.AddMessage(tui.RoleError, "Failed to send text: %v", err)
		} else {
			app.Send(tui.TextSentMsg{PeerID: peerID})
		}
	}

	// Wire OnChangeDisplayName to send to all peers over WebRTC data channels,
	// matching the web client behavior (PeersManager._notifyPeersDisplayNameChanged).
	// Also sends to the server for local confirmation, and updates the local
	// selfDisplayName so that future peer connections receive the new name.
	app.OnChangeDisplayName = func(name string) {
		selfDNMu.Lock()
		selfDisplayName = name
		selfDNMu.Unlock()
		if err := client.SendDisplayNameChanged(name); err != nil {
			logger.Warn("failed to change display name", "error", err)
			app.AddMessage(tui.RoleError, "Failed to change display name: %v", err)
		}
		for _, peerID := range pm.PeerIDs() {
			conn := pm.GetPeerConn(peerID)
			if conn == nil {
				continue
			}
			tm.SetConnection(conn)
			if err := tm.SendDisplayName(name); err != nil {
				logger.Warn("failed to send display name to peer", "peer", peerID, "error", err)
			}
		}
	}

	// Run the event loop with automatic reconnection on disconnect.
	attempt := 0
	for {
		disconnected := runEventLoop(app, client, store, logger, pm, tm, active, &peerNamesMu, peerNames, &selfDNMu, &selfDisplayName, resolveName, flagName, flagRoom)
		if !disconnected {
			// Intentional close (user quit or client.Close() called).
			return
		}

		// Connection lost unexpectedly. Notify TUI and clean up stale state.
		app.Send(tui.ConnectionStatusMsg{Status: tui.StatusDisconnected})
		app.AddMessage(tui.RoleError, "Connection lost")

		// Clear stale peer state -- old WebRTC connections are invalid.
		pm.Close()
		tm.Reset()
		active.clear()
		peerNamesMu.Lock()
		for k := range peerNames {
			delete(peerNames, k)
		}
		peerNamesMu.Unlock()
		app.Send(tui.PeersMsg{Peers: nil})

		// Attempt reconnection with exponential backoff.
		for {
			delay := reconnectBackoff(attempt)
			logger.Info("reconnecting", "attempt", attempt+1, "delay", delay)
			app.Send(tui.ConnectionStatusMsg{Status: tui.StatusReconnecting})

			time.Sleep(delay)

			// If the client was intentionally closed while we were
			// sleeping (e.g. user quit the TUI), stop reconnecting.
			if client.IsClosed() {
				return
			}

			if err := client.Reconnect(); err != nil {
				logger.Warn("reconnect failed", "attempt", attempt+1, "error", err)
				app.AddMessage(tui.RoleError, "Reconnect failed, retrying...")
				attempt++
				continue
			}

			logger.Info("reconnected successfully", "attempt", attempt+1)
			attempt = 0
			break
		}
	}
}

// runEventLoop processes events from the client until the connection is lost
// or intentionally closed. It returns true if the connection was lost
// unexpectedly (and reconnection should be attempted), or false if the client
// was intentionally closed.
func runEventLoop(
	app *tui.App,
	client *pairdrop.Client,
	store pairdrop.PairedDeviceStore,
	logger *slog.Logger,
	pm *pairdrop.PeerManager,
	tm *transfer.TransferManager,
	active *transferState,
	peerNamesMu *sync.RWMutex,
	peerNames map[string]pairdrop.PeerName,
	selfDNMu *sync.RWMutex,
	selfDisplayName *string,
	resolveName func(string) string,
	flagName, flagRoom string,
) (disconnected bool) {
	events := client.Events()

	// pendingPairSecrets tracks room secrets from PairDeviceJoined events
	// whose device hasn't been persisted yet. When a PeerJoined event
	// arrives for a secret room matching one of these, the device is
	// persisted with the peer's actual name.
	pendingPairSecrets := make(map[string]bool)

	// Consume ws-config to get ICE server configuration.
	select {
	case cfg := <-events.WSConfig:
		pm.SetRTCConfig(pairdrop.RTCConfigFromWSConfig(cfg))
	case <-events.Close:
		return !client.IsClosed()
	case <-events.Error:
		return !client.IsClosed()
	}

	for {
		select {
		case dn := <-events.DisplayName:
			// Store the server-assigned display name so we can send it
			// to peers that connect later (see OnPeerConnected).
			selfDNMu.Lock()
			*selfDisplayName = dn.DisplayName
			selfDNMu.Unlock()

			app.Send(tui.DisplayNameMsg{
				DisplayName: dn.DisplayName,
				DeviceName:  dn.DeviceName,
			})
			app.Send(tui.ConnectionStatusMsg{Status: tui.StatusConnected})

			// Now that we're connected, join the IP room for local peer discovery.
			if err := client.JoinIPRoom(); err != nil {
				app.AddMessage(tui.RoleError, "Failed to join IP room: %v", err)
			}

			// Apply --name flag: change display name on the server.
			// Sent after JoinIPRoom so the server has initialized the client's
			// room membership before processing the name change.
			if flagName != "" {
				selfDNMu.Lock()
				*selfDisplayName = flagName
				selfDNMu.Unlock()
				if err := client.SendDisplayNameChanged(flagName); err != nil {
					logger.Warn("failed to set display name from flag", "error", err)
				}
			}

			// Apply --room flag: join a public room on startup.
			if flagRoom != "" {
				if err := client.JoinPublicRoom(flagRoom); err != nil {
					logger.Warn("failed to join room from flag", "error", err)
					app.AddMessage(tui.RoleError, "Failed to join room: %v", err)
				}
			}

			// Send stored room secrets to rejoin paired device rooms.
			if store != nil {
				secrets, err := store.Secrets()
				if err != nil {
					logger.Warn("failed to load room secrets", "error", err)
				} else {
					if err := client.SendRoomSecrets(secrets); err != nil {
						logger.Warn("failed to send room secrets", "error", err)
					}
					app.Send(tui.HasPairedDevicesMsg{Has: len(secrets) > 0})
				}
			}

		case dnc := <-events.DisplayNameChanged:
			app.Send(tui.DisplayNameChangedMsg{
				DisplayName: dnc.DisplayName,
			})

		case pj := <-events.PeerJoined:
			peerNamesMu.Lock()
			peerNames[pj.Peer.ID] = pj.Peer.Name
			peerNamesMu.Unlock()
			app.Send(tui.PeerJoinedMsg{
				Peer: tui.Peer{
					ID:           pj.Peer.ID,
					DisplayName:  pj.Peer.Name.DisplayName,
					DeviceName:   pj.Peer.Name.DeviceName,
					RTCSupported: pj.Peer.RTCSupported,
					RoomType:     pj.RoomType,
					RoomTypes:    map[string]string{pj.RoomType: pj.RoomID},
				},
			})

			// If this peer joined a secret room we just paired with,
			// persist the device now that we have their actual name.
			if pj.RoomType == "secret" && pendingPairSecrets[pj.RoomID] {
				delete(pendingPairSecrets, pj.RoomID)
				if store != nil {
					device := pairdrop.PairedDevice{
						DisplayName: pj.Peer.Name.DisplayName,
						DeviceName:  pj.Peer.Name.DeviceName,
						RoomSecret:  pj.RoomID,
					}
					if err := store.Add(device); err != nil {
						logger.Warn("failed to persist paired device", "error", err)
					}
					app.Send(tui.HasPairedDevicesMsg{Has: true})
				}
			}

		case pl := <-events.PeerLeft:
			if pl.Disconnect {
				peerNamesMu.Lock()
				delete(peerNames, pl.PeerID)
				peerNamesMu.Unlock()
				pm.RemovePeer(pl.PeerID)
			}
			app.Send(tui.PeerLeftMsg{
				PeerID:     pl.PeerID,
				RoomType:   pl.RoomType,
				Disconnect: pl.Disconnect,
			})

		case ps := <-events.Peers:
			peers := make([]tui.Peer, len(ps.Peers))
			peerNamesMu.Lock()
			for i, p := range ps.Peers {
				peerNames[p.ID] = p.Name
				peers[i] = tui.Peer{
					ID:           p.ID,
					DisplayName:  p.Name.DisplayName,
					DeviceName:   p.Name.DeviceName,
					RTCSupported: p.RTCSupported,
					RoomType:     ps.RoomType,
				}
			}
			peerNamesMu.Unlock()
			app.Send(tui.PeersMsg{
				Peers:    peers,
				RoomType: ps.RoomType,
				RoomID:   ps.RoomID,
			})

			// We are the caller for peers already in the room.
			// Initiate WebRTC connections so they can see us.
			for _, p := range ps.Peers {
				if p.RTCSupported {
					go pm.ConnectToPeer(p.ID, ps.RoomType, ps.RoomID)
				}
			}

			// If this is a secret room matching a pending pairing,
			// persist the device using the first peer's name.
			if ps.RoomType == "secret" && pendingPairSecrets[ps.RoomID] && len(ps.Peers) > 0 {
				delete(pendingPairSecrets, ps.RoomID)
				if store != nil {
					p := ps.Peers[0]
					device := pairdrop.PairedDevice{
						DisplayName: p.Name.DisplayName,
						DeviceName:  p.Name.DeviceName,
						RoomSecret:  ps.RoomID,
					}
					if err := store.Add(device); err != nil {
						logger.Warn("failed to persist paired device", "error", err)
					}
					app.Send(tui.HasPairedDevicesMsg{Has: true})
				}
			}

		case sig := <-events.Signal:
			pm.HandleSignal(sig)

		// --- Public room events ---
		case rc := <-events.PublicRoomCreated:
			app.Send(tui.PublicRoomMsg{
				RoomCreated: &tui.RoomCreatedMsg{RoomCode: rc.RoomID},
			})

		case <-events.PublicRoomLeft:
			app.Send(tui.PublicRoomMsg{
				RoomLeft: &tui.RoomLeftMsg{},
			})

		case ri := <-events.PublicRoomIDInvalid:
			app.Send(tui.PublicRoomMsg{
				RoomIDInvalid: &tui.RoomIDInvalidMsg{RoomCode: ri.PublicRoomID},
			})

		// --- Device pairing events ---
		case pi := <-events.PairDeviceInitiated:
			app.Send(tui.PairingInitiatedMsg{
				PairKey:    pi.PairKey,
				RoomSecret: pi.RoomSecret,
			})

		case pj := <-events.PairDeviceJoined:
			app.Send(tui.PairingJoinedMsg{
				RoomSecret: pj.RoomSecret,
				PeerID:     pj.PeerID,
			})

			// Defer persistence until the peer joins the secret room
			// with their actual name (see PeerJoined/Peers handlers).
			if store != nil {
				pendingPairSecrets[pj.RoomSecret] = true
			}

		case <-events.PairDeviceCanceled:
			app.Send(tui.PairingCanceledMsg{})

		case <-events.PairDeviceJoinKeyInvalid:
			app.Send(tui.PairingFailedMsg{Reason: "Invalid pairing code"})

		case <-events.JoinKeyRateLimit:
			app.Send(tui.PairingRateLimitMsg{})

		// --- Paired device room events ---
		case srd := <-events.SecretRoomDeleted:
			if store != nil {
				if err := store.Remove(srd.RoomSecret); err != nil {
					logger.Warn("failed to remove deleted secret room", "error", err)
				}
				if secrets, err := store.Secrets(); err == nil {
					app.Send(tui.HasPairedDevicesMsg{Has: len(secrets) > 0})
				}
			}
			app.Send(tui.SecretRoomDeletedMsg{RoomSecret: srd.RoomSecret})

		case rsr := <-events.RoomSecretRegenerated:
			if store != nil {
				if err := store.UpdateSecret(rsr.OldRoomSecret, rsr.NewRoomSecret); err != nil {
					logger.Warn("failed to update regenerated secret", "error", err)
				}
			}
			app.Send(tui.RoomSecretRegeneratedMsg{
				OldRoomSecret: rsr.OldRoomSecret,
				NewRoomSecret: rsr.NewRoomSecret,
			})

		// --- Transfer events ---
		// Transfer control messages (request, files-transfer-response, text,
		// message-transfer-complete, header, file-transfer-complete) now
		// arrive via the WebRTC data channel and are handled by callbacks
		// set on the TransferManager in bridgeEvents(). The server drops
		// these messages over WebSocket when wsFallback=false.

		case <-events.Progress:
			// Progress from the remote peer via WebSocket is intentionally
			// ignored. The single source of truth is the progressCB
			// callback set on the TransferManager, which reports actual
			// bytes sent/received over the data channel.

		case <-events.Close:
			return !client.IsClosed()

		case <-events.Error:
			return !client.IsClosed()
		}
	}
}
