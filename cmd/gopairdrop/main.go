package main

import (
	"encoding/base64"
	"fmt"
	"log/slog"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/gopairdrop/gopairdrop/internal/pairdrop"
	"github.com/gopairdrop/gopairdrop/internal/tui"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelWarn,
	}))

	events := pairdrop.DefaultEventsFunc()
	client := pairdrop.NewClient(pairdrop.DefaultServer, events, logger)

	app := tui.NewApp()
	app.SetConnectionStatus(tui.StatusConnecting)
	app.PairingURLFunc = pairdrop.DefaultServer.PairingURL
	app.RoomURLFunc = pairdrop.DefaultServer.RoomURL

	wireAppCallbacks(app, client, logger)

	if err := client.Connect(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to connect: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	go bridgeEvents(app, client, logger)

	p := tea.NewProgram(app)
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// wireAppCallbacks sets callbacks on the App that call the PairDrop protocol.
func wireAppCallbacks(app *tui.App, client *pairdrop.Client, logger *slog.Logger) {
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
	app.OnSendText = func(peerID string, text string) {
		if err := client.SendText(text); err != nil {
			logger.Warn("failed to send text", "error", err)
			app.AddMessage(tui.RoleError, "Failed to send text: %v", err)
		} else {
			app.Send(tui.TextSentMsg{PeerID: peerID})
		}
	}
	app.OnAcceptTransfer = func(peerID string) {
		if err := client.SendFilesTransferResponse(true, ""); err != nil {
			logger.Warn("failed to accept transfer", "error", err)
			app.AddMessage(tui.RoleError, "Failed to accept transfer: %v", err)
		}
	}
	app.OnRejectTransfer = func(peerID string) {
		if err := client.SendFilesTransferResponse(false, ""); err != nil {
			logger.Warn("failed to reject transfer", "error", err)
		}
	}
	app.OnSendFiles = func(peerID string, paths []string) {
		// File sending requires a WebRTC data channel to the peer.
		// The PeerManager handles the connection; actual file transfer
		// will be handled via the transfer.TransferManager once data
		// channels are fully wired.
		logger.Info("file send requested", "peer", peerID, "files", len(paths))
		app.AddMessage(tui.RoleInfo, "Preparing to send %d file(s)...", len(paths))
	}
}

func bridgeEvents(app *tui.App, client *pairdrop.Client, logger *slog.Logger) {
	events := client.Events()
	pm := pairdrop.NewPeerManager(client, logger)
	defer pm.Close()

	// Consume ws-config to get ICE server configuration.
	select {
	case cfg := <-events.WSConfig:
		pm.SetRTCConfig(pairdrop.RTCConfigFromWSConfig(cfg))
	case <-events.Close:
		return
	case <-events.Error:
		return
	}

	for {
		select {
		case dn := <-events.DisplayName:
			app.Send(tui.DisplayNameMsg{
				DisplayName: dn.DisplayName,
				DeviceName:  dn.DeviceName,
			})
			app.Send(tui.ConnectionStatusMsg{Status: tui.StatusConnected})

			// Now that we're connected, join the IP room for local peer discovery.
			if err := client.JoinIPRoom(); err != nil {
				app.AddMessage(tui.RoleError, "Failed to join IP room: %v", err)
			}

		case dnc := <-events.DisplayNameChanged:
			app.Send(tui.DisplayNameChangedMsg{
				DisplayName: dnc.DisplayName,
			})

		case pj := <-events.PeerJoined:
			app.Send(tui.PeerJoinedMsg{
				Peer: tui.Peer{
					ID:           pj.Peer.ID,
					DisplayName:  pj.Peer.Name.DisplayName,
					DeviceName:   pj.Peer.Name.DeviceName,
					RTCSupported: pj.Peer.RTCSupported,
				},
			})

		case pl := <-events.PeerLeft:
			app.Send(tui.PeerLeftMsg{PeerID: pl.PeerID})
			pm.RemovePeer(pl.PeerID)

		case ps := <-events.Peers:
			peers := make([]tui.Peer, len(ps.Peers))
			for i, p := range ps.Peers {
				peers[i] = tui.Peer{
					ID:           p.ID,
					DisplayName:  p.Name.DisplayName,
					DeviceName:   p.Name.DeviceName,
					RTCSupported: p.RTCSupported,
				}
			}
			app.Send(tui.PeersMsg{Peers: peers})

			// We are the caller for peers already in the room.
			// Initiate WebRTC connections so they can see us.
			for _, p := range ps.Peers {
				if p.RTCSupported {
					go pm.ConnectToPeer(p.ID, ps.RoomType, ps.RoomID)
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

		case <-events.PairDeviceCanceled:
			app.Send(tui.PairingCanceledMsg{})

		case <-events.PairDeviceJoinKeyInvalid:
			app.Send(tui.PairingFailedMsg{Reason: "Invalid pairing code"})

		case <-events.JoinKeyRateLimit:
			app.Send(tui.PairingRateLimitMsg{})

		// --- Transfer events ---
		case prog := <-events.Progress:
			app.Send(tui.TransferProgressMsg{
				Progress: prog.Progress,
			})

		case <-events.FileTransferComplete:
			app.Send(tui.TransferCompleteMsg{})

		case resp := <-events.FilesTransferResponse:
			if !resp.Accepted {
				app.Send(tui.TransferFailedMsg{
					Error: "Transfer rejected: " + resp.Reason,
				})
			}

		// --- Text events ---
		case txt := <-events.Text:
			decoded, err := base64.StdEncoding.DecodeString(txt.Text)
			if err != nil {
				logger.Warn("failed to decode text message", "error", err)
				continue
			}
			app.Send(tui.TextReceivedMsg{
				Text: string(decoded),
			})

		case <-events.Close:
			return

		case <-events.Error:
			return
		}
	}
}
