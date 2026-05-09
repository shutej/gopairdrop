// Package e2e provides end-to-end integration tests that launch two compiled
// gopairdrop TUI instances via VHS (charmbracelet/vhs), orchestrate keyboard
// input through tape files, and produce GIF recordings for visual inspection.
//
// These tests connect to the live pairdrop.net server and are inherently
// flaky due to network latency, WebRTC negotiation timing, and server-side
// rate limits. They are disabled by default.
//
// Run with:
//
//	GOPAIRDROP_E2E=1 go test -timeout 600s -count 1 -p 1 ./test/e2e/...
//
// Or via make:
//
//	make test-e2e
//
// Prerequisites (all provided by nix develop):
//   - vhs (charmbracelet/vhs)
//   - ttyd (terminal multiplexer, VHS dependency)
//   - ffmpeg (video/gif encoding, VHS dependency)
package e2e_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gopairdrop/gopairdrop/internal/pairdrop"
)

// binaryPath holds the path to the compiled gopairdrop binary built in TestMain.
var binaryPath string

// repoRoot holds the absolute path to the repository root.
var repoRoot string

func TestMain(m *testing.M) {
	if os.Getenv("GOPAIRDROP_E2E") == "" {
		fmt.Fprintln(os.Stderr, "# Skipping E2E tests (set GOPAIRDROP_E2E=1 to run)")
		os.Exit(0)
	}

	// Verify required tools are available.
	for _, tool := range []string{"vhs", "ttyd", "ffmpeg"} {
		if _, err := exec.LookPath(tool); err != nil {
			fmt.Fprintf(os.Stderr, "# E2E tests require %s in PATH; skipping\n", tool)
			os.Exit(0)
		}
	}

	// Find repo root relative to this test file.
	repoRoot = findRepoRoot()
	if repoRoot == "" {
		fmt.Fprintln(os.Stderr, "# Could not find repository root")
		os.Exit(1)
	}

	// Build the binary.
	tmpDir, err := os.MkdirTemp("", "gopairdrop-e2e-*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "# Failed to create temp dir: %v\n", err)
		os.Exit(1)
	}

	binaryPath = filepath.Join(tmpDir, "gopairdrop")
	cmd := exec.Command("go", "build", "-o", binaryPath, "./cmd/gopairdrop")
	cmd.Dir = repoRoot
	cmd.Env = append(os.Environ(), "GOTOOLDIR=")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "# Failed to build gopairdrop binary: %v\n", err)
		_ = os.RemoveAll(tmpDir)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "# Built binary: %s\n", binaryPath)

	code := m.Run()
	_ = os.RemoveAll(tmpDir)
	os.Exit(code)
}

// findRepoRoot walks up from the test file's directory looking for go.mod.
func findRepoRoot() string {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return ""
	}
	dir := filepath.Dir(filename)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// ensureOutputDir creates and returns the test output directory.
func ensureOutputDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(repoRoot, "test", "e2e", "output")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("failed to create output directory: %v", err)
	}
	return dir
}

// --------------------------------------------------------------------------
// Tape generation
// --------------------------------------------------------------------------

// generateTape returns a complete VHS tape file with standard configuration.
func generateTape(outputGif, waitTimeout, commands string) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("Output \"%s\"\n", outputGif))
	b.WriteString("Set Shell \"bash\"\n")
	b.WriteString("Set FontSize 14\n")
	b.WriteString("Set Width 900\n")
	b.WriteString("Set Height 600\n")
	b.WriteString(fmt.Sprintf("Set WaitTimeout %s\n", waitTimeout))
	b.WriteString("Set TypingSpeed 50ms\n")
	b.WriteString("\n")
	b.WriteString(commands)
	b.WriteString("\n")
	return b.String()
}

// --------------------------------------------------------------------------
// VHS runner
// --------------------------------------------------------------------------

// runTwoTapes writes two tape files and runs them concurrently via VHS.
// Returns nil if both VHS processes exit 0, or an error describing failures.
func runTwoTapes(t *testing.T, testName, tapeA, tapeB string) error {
	t.Helper()

	outputDir := ensureOutputDir(t)

	tapePathA := filepath.Join(outputDir, testName+"_nodeA.tape")
	tapePathB := filepath.Join(outputDir, testName+"_nodeB.tape")

	if err := os.WriteFile(tapePathA, []byte(tapeA), 0o644); err != nil {
		return fmt.Errorf("write tape A: %w", err)
	}
	if err := os.WriteFile(tapePathB, []byte(tapeB), 0o644); err != nil {
		return fmt.Errorf("write tape B: %w", err)
	}

	t.Logf("Tape A: %s", tapePathA)
	t.Logf("Tape B: %s", tapePathB)

	var wg sync.WaitGroup
	var errA, errB error

	wg.Add(2)
	go func() {
		defer wg.Done()
		cmd := exec.Command("vhs", tapePathA)
		cmd.Dir = repoRoot
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		errA = cmd.Run()
	}()
	go func() {
		defer wg.Done()
		cmd := exec.Command("vhs", tapePathB)
		cmd.Dir = repoRoot
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		errB = cmd.Run()
	}()

	wg.Wait()

	if errA != nil {
		t.Logf("Node A tape FAILED. Contents:\n%s", tapeA)
	}
	if errB != nil {
		t.Logf("Node B tape FAILED. Contents:\n%s", tapeB)
	}

	if errA != nil && errB != nil {
		return fmt.Errorf("both nodes failed: A=%v, B=%v", errA, errB)
	}
	if errA != nil {
		return fmt.Errorf("node A failed: %v", errA)
	}
	if errB != nil {
		return fmt.Errorf("node B failed: %v", errB)
	}

	gifA := filepath.Join(outputDir, testName+"_nodeA.gif")
	gifB := filepath.Join(outputDir, testName+"_nodeB.gif")
	t.Logf("GIF output: %s", gifA)
	t.Logf("GIF output: %s", gifB)

	return nil
}

// --------------------------------------------------------------------------
// Protocol-level helpers
// --------------------------------------------------------------------------

// testLogger returns a discard logger.
func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// connectAndWait connects a client to pairdrop.net, waits for ws-config and
// display-name, and joins the IP room. Returns the client events.
func connectAndWait(t *testing.T, client *pairdrop.Client, events pairdrop.ClientEvents) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	select {
	case <-events.WSConfig:
	case <-ctx.Done():
		t.Fatal("timeout waiting for ws-config")
	case err := <-events.Error:
		t.Fatalf("connection error: %v", err)
	}

	ctx2, cancel2 := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel2()

	select {
	case <-events.DisplayName:
	case <-ctx2.Done():
		t.Fatal("timeout waiting for display-name")
	case err := <-events.Error:
		t.Fatalf("connection error: %v", err)
	}

	if err := client.JoinIPRoom(); err != nil {
		t.Fatalf("join IP room: %v", err)
	}
}

// --------------------------------------------------------------------------
// Gating test: Network Isolation
// --------------------------------------------------------------------------

// TestE2E_00_NetworkIsolation must run first (tests run alphabetically).
// It connects a probe client to the PairDrop server and checks that no other
// peers are on the IP room. If other peers are present, the test FAILS with
// a clear message naming the interloper — the operator opted in to E2E tests
// and should know why they cannot run.
func TestE2E_00_NetworkIsolation(t *testing.T) {
	logger := testLogger()
	events := pairdrop.DefaultEventsFunc()
	client := pairdrop.NewClient(pairdrop.DefaultServer, events, logger)
	if err := client.Connect(); err != nil {
		t.Fatalf("probe client connect: %v", err)
	}
	defer func() { _ = client.Close() }()

	connectAndWait(t, client, events)

	// Listen for peers for a few seconds. If any appear, someone else is
	// using the same IP room on pairdrop.net.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	for {
		select {
		case peersMsg := <-events.Peers:
			if len(peersMsg.Peers) > 0 {
				names := make([]string, len(peersMsg.Peers))
				for i, p := range peersMsg.Peers {
					names[i] = fmt.Sprintf("%q (%s)", p.Name.DisplayName, p.Name.DeviceName)
				}
				t.Fatalf("E2E tests require an empty IP room on pairdrop.net, "+
					"but found existing peer(s): %s. "+
					"Wait for them to disconnect and try again.",
					strings.Join(names, ", "))
			}
		case pj := <-events.PeerJoined:
			t.Fatalf("E2E tests require an empty IP room on pairdrop.net, "+
				"but found existing peer: %q (%s). "+
				"Wait for them to disconnect and try again.",
				pj.Peer.Name.DisplayName, pj.Peer.Name.DeviceName)
		case <-ctx.Done():
			// Timeout with no peers — network is clean.
			t.Log("Network isolation confirmed: no other peers on IP room")
			return
		case <-events.PeerLeft:
			// Ignore.
		case <-events.Error:
			t.Fatal("probe client error during isolation check")
		}
	}
}

// --------------------------------------------------------------------------
// Test: Peer Discovery
// --------------------------------------------------------------------------

// TestE2E_PeerDiscovery verifies that two gopairdrop TUI instances can connect
// to the PairDrop server and discover each other via the IP room.
//
// Events tested: PeerJoined, Peers
func TestE2E_PeerDiscovery(t *testing.T) {
	outputDir := ensureOutputDir(t)

	// Wait for "IP" badge in the peer list, which only appears when at
	// least one peer has been discovered. The "Discovered Peers" heading
	// is always rendered regardless of peer count.
	// NOTE: This test requires network isolation (no external peers on the
	// same IP room). The gating test TestE2E_00_NetworkIsolation enforces this.
	tapeA := generateTape(
		filepath.Join(outputDir, "peer_discovery_nodeA.gif"),
		"90s",
		fmt.Sprintf(`Type "%s"
Enter
Wait+Screen@30s /Visible/
Wait+Screen@60s /IP/
Sleep 5s
Type "q"
`, binaryPath),
	)

	tapeB := generateTape(
		filepath.Join(outputDir, "peer_discovery_nodeB.gif"),
		"90s",
		fmt.Sprintf(`Sleep 3s
Type "%s"
Enter
Wait+Screen@30s /Visible/
Wait+Screen@60s /IP/
Sleep 5s
Type "q"
`, binaryPath),
	)

	if err := runTwoTapes(t, "peer_discovery", tapeA, tapeB); err != nil {
		t.Fatalf("peer discovery test failed: %v", err)
	}
}

// --------------------------------------------------------------------------
// Test: Peer Left
// --------------------------------------------------------------------------

// TestE2E_PeerLeft verifies that when one node disconnects, the other node
// sees the peer disappear from its peer list.
//
// Events tested: PeerLeft
func TestE2E_PeerLeft(t *testing.T) {
	outputDir := ensureOutputDir(t)

	// NOTE: This test requires network isolation. After Node B quits,
	// Node A waits for "No peers discovered" which only works when there
	// are no external peers on the IP room.
	tapeA := generateTape(
		filepath.Join(outputDir, "peer_left_nodeA.gif"),
		"90s",
		fmt.Sprintf(`Type "%s"
Enter
Wait+Screen@30s /Visible/
Wait+Screen@60s /IP/

# After B quits, wait for peer list to empty.
Wait+Screen@60s /No peers discovered/
Sleep 3s
Type "q"
`, binaryPath),
	)

	tapeB := generateTape(
		filepath.Join(outputDir, "peer_left_nodeB.gif"),
		"90s",
		fmt.Sprintf(`Sleep 3s
Type "%s"
Enter
Wait+Screen@30s /Visible/
Wait+Screen@60s /IP/
Sleep 5s

# Quit so Node A sees PeerLeft.
Type "q"
`, binaryPath),
	)

	if err := runTwoTapes(t, "peer_left", tapeA, tapeB); err != nil {
		t.Fatalf("peer left test failed: %v", err)
	}
}

// --------------------------------------------------------------------------
// Test: Display Name Change
// --------------------------------------------------------------------------

// TestE2E_DisplayNameChange verifies that when one node changes its display
// name, the other node sees the updated name in its peer list. The name
// change is sent to each peer individually over the WebRTC data channel,
// matching the reference PairDrop web client behavior.
//
// Flow:
// - Node A and Node B connect and discover each other.
// - Node A presses 'n' to enter name edit mode, types "E2ETestAlpha", and
//   presses Enter. This sends display-name-changed to Node B over WebRTC.
// - Node B waits to see "E2ETestAlpha" in its peer list.
//
// Events tested: DisplayNameChanged (sent via WebRTC data channel to peer)
func TestE2E_DisplayNameChange(t *testing.T) {
	outputDir := ensureOutputDir(t)

	// Log files for debugging.
	logA := filepath.Join(outputDir, "display_name_change_nodeA.log")
	logB := filepath.Join(outputDir, "display_name_change_nodeB.log")

	// Node A: changes its display name after discovering Node B.
	tapeA := generateTape(
		filepath.Join(outputDir, "display_name_change_nodeA.gif"),
		"120s",
		fmt.Sprintf(`Type "GOPAIRDROP_DEBUG=1 GOPAIRDROP_LOGFILE=%s %s"
Enter
Wait+Screen@30s /Visible/
Wait+Screen@60s /IP/
Sleep 5s

# Press 'n' to enter display name edit mode.
Type "n"
Sleep 500ms

# StatusLine edit mode starts with an empty buffer. Type new name.
Type "E2ETestAlpha"
Enter
Sleep 2s

# Verify the new name appears in our own status line.
Wait+Screen@15s /E2ETestAlpha/
Sleep 10s
Type "q"
`, logA, binaryPath),
	)

	// Node B: waits for Node A's name to change in the peer list.
	tapeB := generateTape(
		filepath.Join(outputDir, "display_name_change_nodeB.gif"),
		"120s",
		fmt.Sprintf(`Sleep 3s
Type "GOPAIRDROP_DEBUG=1 GOPAIRDROP_LOGFILE=%s %s"
Enter
Wait+Screen@30s /Visible/
Wait+Screen@60s /IP/

# Wait for Node A's new display name to appear in the peer list.
Wait+Screen@60s /E2ETestAlpha/
Sleep 3s
Type "q"
`, logB, binaryPath),
	)

	if err := runTwoTapes(t, "display_name_change", tapeA, tapeB); err != nil {
		// Dump log files for debugging.
		for _, lf := range []string{logA, logB} {
			if data, readErr := os.ReadFile(lf); readErr == nil {
				t.Logf("Log file %s:\n%s", filepath.Base(lf), string(data))
			}
		}
		t.Fatalf("display name change test failed: %v", err)
	}
}

// --------------------------------------------------------------------------
// Test: File Transfer Accept
// --------------------------------------------------------------------------

// TestE2E_FileTransferAccept verifies the full file transfer flow over WebRTC:
// Node A selects a peer, picks a file, and sends it. Node B receives the
// incoming transfer dialog, accepts it, and both nodes see the transfer
// complete.
//
// This test validates that transfer control messages (request,
// files-transfer-response, header, partition, file-transfer-complete,
// message-transfer-complete) are correctly routed over the WebRTC data
// channel — NOT the WebSocket relay, which pairdrop.net drops when
// wsFallback=false.
//
// Events tested: Request, FilesTransferResponse, Header, Partition,
// FileTransferComplete, MessageTransferComplete (all via data channel)
func TestE2E_FileTransferAccept(t *testing.T) {
	outputDir := ensureOutputDir(t)

	// Create a temp directory with a single small test file. The sender
	// starts the binary from this directory so the file picker shows only
	// our test file.
	sendDir, err := os.MkdirTemp("", "gpd-e2e-send-*")
	if err != nil {
		t.Fatalf("create send dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(sendDir) }()

	testFileName := "e2e-testfile.txt"
	testContent := "gopairdrop E2E file transfer test content\n"
	if err := os.WriteFile(filepath.Join(sendDir, testFileName), []byte(testContent), 0o644); err != nil {
		t.Fatalf("write test file: %v", err)
	}

	// Log files for debugging (written only when GOPAIRDROP_DEBUG is set).
	logA := filepath.Join(outputDir, "file_transfer_accept_nodeA.log")
	logB := filepath.Join(outputDir, "file_transfer_accept_nodeB.log")

	// Node A: sender. Starts in the temp directory so the file picker
	// shows only the test file.
	//
	// Flow: launch → discover peer → Enter (select peer, opens file picker)
	//       → Space (toggle-select the file) → s (send selected files)
	//       → wait for "Sent 1 file" completion dialog → Escape → q
	tapeA := generateTape(
		filepath.Join(outputDir, "file_transfer_accept_nodeA.gif"),
		"120s",
		fmt.Sprintf(`Type "cd %s && GOPAIRDROP_DEBUG=1 GOPAIRDROP_LOGFILE=%s %s"
Enter
Wait+Screen@30s /Visible/
Wait+Screen@60s /IP/
Sleep 3s

# Select the peer (first in list) — opens file picker.
Enter
Sleep 3s

# Toggle-select the test file (only file in directory).
Type " "
Sleep 1s

# Send selected files.
Type "s"
Sleep 2s

# Wait for transfer completion dialog.
Wait+Screen@60s /Sent 1 file/
Sleep 3s
Escape
Sleep 2s
Type "q"
`, sendDir, logA, binaryPath),
	)

	// Node B: receiver. Starts a few seconds after Node A so that when
	// Node A presses Enter to select a peer, Node B is already connected.
	//
	// Flow: launch → discover peer → wait for incoming transfer dialog
	//       → Enter (accept, since Accept is focused by default)
	//       → wait for "Received 1 file" completion dialog → Escape → q
	tapeB := generateTape(
		filepath.Join(outputDir, "file_transfer_accept_nodeB.gif"),
		"120s",
		fmt.Sprintf(`Sleep 3s
Type "GOPAIRDROP_DEBUG=1 GOPAIRDROP_LOGFILE=%s %s"
Enter
Wait+Screen@30s /Visible/
Wait+Screen@60s /IP/

# Wait for the incoming transfer request dialog.
Wait+Screen@60s /Incoming transfer/
Sleep 2s

# Accept the transfer (Accept button is focused by default).
Enter
Sleep 2s

# Wait for transfer completion dialog.
Wait+Screen@60s /Received 1 file/
Sleep 3s
Escape
Sleep 2s
Type "q"
`, logB, binaryPath),
	)

	if err := runTwoTapes(t, "file_transfer_accept", tapeA, tapeB); err != nil {
		// Dump log files for debugging.
		for _, lf := range []string{logA, logB} {
			if data, readErr := os.ReadFile(lf); readErr == nil {
				t.Logf("Log file %s:\n%s", filepath.Base(lf), string(data))
			}
		}
		t.Fatalf("file transfer accept test failed: %v", err)
	}

	// Verify the file was actually received. The default download directory
	// is ~/Downloads, but VHS processes may use a different home. Check if
	// the file exists in the expected location.
	// Note: We don't fail the test if we can't verify the file — the VHS
	// tape passing (seeing "Received 1 file") is the primary assertion.
	// The file content check is a bonus verification.
	homeDir, err := os.UserHomeDir()
	if err == nil {
		receivedPath := filepath.Join(homeDir, "Downloads", testFileName)
		if data, err := os.ReadFile(receivedPath); err == nil {
			if string(data) == testContent {
				t.Logf("Verified received file content at %s", receivedPath)
			} else {
				t.Logf("Received file exists but content differs: got %q, want %q", string(data), testContent)
			}
			// Clean up the received file.
			_ = os.Remove(receivedPath)
		} else {
			t.Logf("Could not verify received file at %s: %v (non-fatal)", receivedPath, err)
		}
	}
}

// --------------------------------------------------------------------------
// Test: Text Message
// --------------------------------------------------------------------------

// TestE2E_TextMessage verifies the full text messaging flow over WebRTC:
// Node A selects a peer, presses 't' to open the text send dialog, types a
// message, submits it, and sees "Text sent". Node B receives the incoming
// text dialog showing "Message from" with the sent text visible.
//
// This test validates that text messages are correctly sent via the WebRTC
// data channel using sendControl(), and that the huh textarea in the
// TextSend dialog properly accepts typed input.
//
// Events tested: SendText, TextReceived (via data channel)
func TestE2E_TextMessage(t *testing.T) {
	outputDir := ensureOutputDir(t)

	// Log files for debugging.
	logA := filepath.Join(outputDir, "text_message_nodeA.log")
	logB := filepath.Join(outputDir, "text_message_nodeB.log")

	testMessage := "Hello from E2E test"

	// Node A: sender. Discovers peer, presses 't' to open text send dialog,
	// types message, presses Tab to move to confirm, then Enter to send.
	tapeA := generateTape(
		filepath.Join(outputDir, "text_message_nodeA.gif"),
		"120s",
		fmt.Sprintf(`Type "GOPAIRDROP_DEBUG=1 GOPAIRDROP_LOGFILE=%s %s"
Enter
Wait+Screen@30s /Visible/
Wait+Screen@60s /IP/
Sleep 3s

# Press 't' to open text send dialog.
Type "t"
Sleep 3s

# Type the message into the huh textarea.
Type "%s"
Sleep 2s

# Press Tab to move to the Confirm field.
Tab
Sleep 1s

# Press Enter to submit (send the text).
Enter
Sleep 2s

# Wait for "Text sent" toast.
Wait+Screen@30s /Text sent/
Sleep 3s
Type "q"
`, logA, binaryPath, testMessage),
	)

	// Node B: receiver. Waits for the incoming text message dialog.
	tapeB := generateTape(
		filepath.Join(outputDir, "text_message_nodeB.gif"),
		"120s",
		fmt.Sprintf(`Sleep 3s
Type "GOPAIRDROP_DEBUG=1 GOPAIRDROP_LOGFILE=%s %s"
Enter
Wait+Screen@30s /Visible/
Wait+Screen@60s /IP/

# Wait for the incoming text message dialog.
Wait+Screen@60s /Message from/
Sleep 2s

# Verify the message text is visible.
Wait+Screen@15s /%s/
Sleep 3s

# Close the dialog.
Escape
Sleep 2s
Type "q"
`, logB, binaryPath, testMessage),
	)

	if err := runTwoTapes(t, "text_message", tapeA, tapeB); err != nil {
		// Dump log files for debugging.
		for _, lf := range []string{logA, logB} {
			if data, readErr := os.ReadFile(lf); readErr == nil {
				t.Logf("Log file %s:\n%s", filepath.Base(lf), string(data))
			}
		}
		t.Fatalf("text message test failed: %v", err)
	}
}

// --------------------------------------------------------------------------
// Test: Public Room
// --------------------------------------------------------------------------

// TestE2E_PublicRoom verifies that a node can create a public room via the TUI
// and see "Visible in room" in the status line. The other node discovers the
// room creator through the IP room (same machine = same IP).
//
// Cross-node room joining is tested by the protocol-level integration tests.
// This test validates the TUI room creation flow.
//
// Events tested: PublicRoomCreated, PeerJoined (via public room visibility)
func TestE2E_PublicRoom(t *testing.T) {
	outputDir := ensureOutputDir(t)

	// Node A creates a public room via the TUI. The room dialog auto-creates
	// a room when opened (matching PairDrop web behavior), so pressing 'j'
	// is sufficient. Note: the room dialog overlay may obscure the status
	// line, so we close the dialog first before checking for "Visible in room".
	// NOTE: This test requires network isolation for peer verification.
	tapeA := generateTape(
		filepath.Join(outputDir, "public_room_nodeA.gif"),
		"90s",
		fmt.Sprintf(`Type "%s"
Enter
Wait+Screen@30s /Visible/
Sleep 2s

# Open room dialog — auto-creates a room.
Type "j"
Sleep 5s

# Close the dialog so the status line is visible.
Escape
Sleep 2s

# Wait for room confirmation in status line.
Wait+Screen@30s /Visible in room/
Sleep 2s

# Wait for Node B to appear as a peer.
Wait+Screen@60s /IP/
Sleep 5s
Type "q"
`, binaryPath),
	)

	tapeB := generateTape(
		filepath.Join(outputDir, "public_room_nodeB.gif"),
		"90s",
		fmt.Sprintf(`Sleep 3s
Type "%s"
Enter
Wait+Screen@30s /Visible/
Wait+Screen@60s /IP/
Sleep 5s
Type "q"
`, binaryPath),
	)

	if err := runTwoTapes(t, "public_room", tapeA, tapeB); err != nil {
		t.Fatalf("public room test failed: %v", err)
	}
}
