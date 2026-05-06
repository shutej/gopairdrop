package main

import (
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

	if err := client.Connect(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to connect: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	go bridgeEvents(app, client)

	p := tea.NewProgram(app)
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func bridgeEvents(app *tui.App, client *pairdrop.Client) {
	events := client.Events()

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

		case <-events.Close:
			return

		case <-events.Error:
			return
		}
	}
}
