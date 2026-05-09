package tui

import (
	"strings"
	"testing"
)

func TestNewPeerList(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	if pl.Len() != 0 {
		t.Errorf("expected empty peer list, got %d", pl.Len())
	}
	if pl.SelectedPeer() != nil {
		t.Error("expected nil selected peer for empty list")
	}
	if pl.SelectedIndex() != 0 {
		t.Errorf("expected selected index 0, got %d", pl.SelectedIndex())
	}
}

func TestPeerList_SetPeers(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	pl.SetPeers([]Peer{
		{ID: "p1", DisplayName: "Alice"},
		{ID: "p2", DisplayName: "Bob"},
	})

	if pl.Len() != 2 {
		t.Fatalf("expected 2 peers, got %d", pl.Len())
	}
	if pl.SelectedIndex() != 0 {
		t.Errorf("expected selection reset to 0, got %d", pl.SelectedIndex())
	}
}

func TestPeerList_SetPeers_ResetsSelection(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	pl.SetPeers([]Peer{{ID: "p1"}, {ID: "p2"}, {ID: "p3"}})
	pl.SelectNext()
	pl.SelectNext() // selected = 2

	pl.SetPeers([]Peer{{ID: "p4"}})
	if pl.SelectedIndex() != 0 {
		t.Errorf("expected selection reset to 0 after SetPeers, got %d", pl.SelectedIndex())
	}
}

func TestPeerList_AddPeer(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	pl.AddPeer(Peer{ID: "p1", DisplayName: "Alice", DeviceName: "Mac"})

	if pl.Len() != 1 {
		t.Fatalf("expected 1 peer, got %d", pl.Len())
	}
	if pl.Peers()[0].DisplayName != "Alice" {
		t.Errorf("expected Alice, got %s", pl.Peers()[0].DisplayName)
	}
}

func TestPeerList_AddPeer_Deduplicates(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	pl.AddPeer(Peer{ID: "p1", DisplayName: "Alice", DeviceName: "Mac"})
	pl.AddPeer(Peer{ID: "p2", DisplayName: "Bob", DeviceName: "PC"})

	// Re-add p1 with updated name — should update in place, not append.
	pl.AddPeer(Peer{ID: "p1", DisplayName: "Alice2", DeviceName: "Linux"})

	if pl.Len() != 2 {
		t.Fatalf("expected 2 peers after dedup, got %d", pl.Len())
	}
	if pl.Peers()[0].DisplayName != "Alice2" {
		t.Errorf("expected updated name Alice2, got %s", pl.Peers()[0].DisplayName)
	}
	if pl.Peers()[0].DeviceName != "Linux" {
		t.Errorf("expected updated device Linux, got %s", pl.Peers()[0].DeviceName)
	}
}

func TestPeerList_RemovePeer(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	pl.SetPeers([]Peer{
		{ID: "p1", DisplayName: "Alice"},
		{ID: "p2", DisplayName: "Bob"},
	})
	pl.SelectNext() // select Bob

	pl.RemovePeer("p1")

	if pl.Len() != 1 {
		t.Fatalf("expected 1 peer, got %d", pl.Len())
	}
	if pl.Peers()[0].ID != "p2" {
		t.Errorf("expected peer p2, got %s", pl.Peers()[0].ID)
	}
}

func TestPeerList_RemovePeer_AdjustsSelection(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	pl.SetPeers([]Peer{{ID: "p1"}, {ID: "p2"}})
	pl.SelectNext() // select p2 (index 1)

	pl.RemovePeer("p2") // remove selected peer

	if pl.SelectedIndex() != 0 {
		t.Errorf("expected selection adjusted to 0, got %d", pl.SelectedIndex())
	}
}

func TestPeerList_RemovePeer_Nonexistent(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	pl.SetPeers([]Peer{{ID: "p1"}})

	pl.RemovePeer("nonexistent")

	if pl.Len() != 1 {
		t.Errorf("expected 1 peer after removing nonexistent, got %d", pl.Len())
	}
}

func TestPeerList_RemovePeer_EmptyList(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	pl.RemovePeer("p1") // should not panic
	if pl.Len() != 0 {
		t.Errorf("expected 0 peers, got %d", pl.Len())
	}
}

func TestPeerList_RemovePeer_LastPeer(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	pl.SetPeers([]Peer{{ID: "p1"}})

	pl.RemovePeer("p1")

	if pl.Len() != 0 {
		t.Errorf("expected 0 peers, got %d", pl.Len())
	}
	if pl.SelectedIndex() != 0 {
		t.Errorf("expected selection 0, got %d", pl.SelectedIndex())
	}
	if pl.SelectedPeer() != nil {
		t.Error("expected nil selected peer after removing last")
	}
}

func TestPeerList_SelectNext(t *testing.T) {
	tests := []struct {
		name     string
		peers    []Peer
		initial  int
		expected int
	}{
		{"basic", []Peer{{ID: "p1"}, {ID: "p2"}, {ID: "p3"}}, 0, 1},
		{"wrap around", []Peer{{ID: "p1"}, {ID: "p2"}, {ID: "p3"}}, 2, 0},
		{"single peer", []Peer{{ID: "p1"}}, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pl := NewPeerList(DefaultTheme())
			pl.SetPeers(tt.peers)
			// Advance to initial position.
			for i := 0; i < tt.initial; i++ {
				pl.SelectNext()
			}
			pl.SelectNext()
			if pl.SelectedIndex() != tt.expected {
				t.Errorf("expected %d, got %d", tt.expected, pl.SelectedIndex())
			}
		})
	}
}

func TestPeerList_SelectNext_EmptyList(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	pl.SelectNext() // should not panic
	if pl.SelectedIndex() != 0 {
		t.Errorf("expected 0, got %d", pl.SelectedIndex())
	}
}

func TestPeerList_SelectPrev(t *testing.T) {
	tests := []struct {
		name     string
		peers    []Peer
		initial  int
		expected int
	}{
		{"basic", []Peer{{ID: "p1"}, {ID: "p2"}, {ID: "p3"}}, 1, 0},
		{"wrap around", []Peer{{ID: "p1"}, {ID: "p2"}, {ID: "p3"}}, 0, 2},
		{"single peer", []Peer{{ID: "p1"}}, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pl := NewPeerList(DefaultTheme())
			pl.SetPeers(tt.peers)
			for i := 0; i < tt.initial; i++ {
				pl.SelectNext()
			}
			pl.SelectPrev()
			if pl.SelectedIndex() != tt.expected {
				t.Errorf("expected %d, got %d", tt.expected, pl.SelectedIndex())
			}
		})
	}
}

func TestPeerList_SelectPrev_EmptyList(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	pl.SelectPrev() // should not panic
	if pl.SelectedIndex() != 0 {
		t.Errorf("expected 0, got %d", pl.SelectedIndex())
	}
}

func TestPeerList_SelectIndex(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	pl.SetPeers([]Peer{{ID: "p1"}, {ID: "p2"}, {ID: "p3"}})

	if !pl.SelectIndex(2) {
		t.Error("expected SelectIndex(2) to succeed")
	}
	if pl.SelectedIndex() != 2 {
		t.Errorf("expected 2, got %d", pl.SelectedIndex())
	}
}

func TestPeerList_SelectIndex_OutOfBounds(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	pl.SetPeers([]Peer{{ID: "p1"}})

	if pl.SelectIndex(-1) {
		t.Error("expected SelectIndex(-1) to fail")
	}
	if pl.SelectIndex(1) {
		t.Error("expected SelectIndex(1) to fail for 1-element list")
	}
	if pl.SelectIndex(100) {
		t.Error("expected SelectIndex(100) to fail")
	}
}

func TestPeerList_SelectedPeer(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	pl.SetPeers([]Peer{
		{ID: "p1", DisplayName: "Alice"},
		{ID: "p2", DisplayName: "Bob"},
	})

	peer := pl.SelectedPeer()
	if peer == nil {
		t.Fatal("expected non-nil peer")
	}
	if peer.ID != "p1" {
		t.Errorf("expected p1, got %s", peer.ID)
	}

	pl.SelectNext()
	peer = pl.SelectedPeer()
	if peer == nil {
		t.Fatal("expected non-nil peer")
	}
	if peer.ID != "p2" {
		t.Errorf("expected p2, got %s", peer.ID)
	}
}

func TestPeerList_SelectedPeer_Empty(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	if pl.SelectedPeer() != nil {
		t.Error("expected nil for empty list")
	}
}

func TestPeerList_ResolveName(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	pl.SetPeers([]Peer{
		{ID: "p1", DisplayName: "Alice"},
		{ID: "p2", DisplayName: "Bob"},
	})

	if pl.ResolveName("p1") != "Alice" {
		t.Errorf("expected Alice, got %s", pl.ResolveName("p1"))
	}
	if pl.ResolveName("p2") != "Bob" {
		t.Errorf("expected Bob, got %s", pl.ResolveName("p2"))
	}
	if pl.ResolveName("unknown") != "A peer" {
		t.Errorf("expected 'A peer', got %s", pl.ResolveName("unknown"))
	}
}

func TestPeerList_HandleMouseClick(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	pl.SetPeers([]Peer{{ID: "p1"}, {ID: "p2"}, {ID: "p3"}})

	tests := []struct {
		name     string
		row      int
		consumed bool
		expected int
	}{
		{"click first peer", 0, true, 0},
		{"click second peer", 1, true, 1},
		{"click third peer", 2, true, 2},
		{"click above list", -1, false, 2},
		{"click below list", 3, false, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			consumed := pl.HandleMouseClick(tt.row)
			if consumed != tt.consumed {
				t.Errorf("expected consumed=%v, got %v", tt.consumed, consumed)
			}
			if pl.SelectedIndex() != tt.expected {
				t.Errorf("expected selected=%d, got %d", tt.expected, pl.SelectedIndex())
			}
		})
	}
}

func TestPeerList_HandleMouseClick_EmptyList(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	if pl.HandleMouseClick(0) {
		t.Error("expected click to not be consumed on empty list")
	}
}

func TestPeerList_Render_Empty(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	view := pl.Render(44)

	if view == "" {
		t.Fatal("expected non-empty view")
	}
	if !containsText(view, "Discovered Peers") {
		t.Error("expected 'Discovered Peers' title")
	}
	if !containsText(view, "No peers discovered") {
		t.Error("expected 'No peers discovered' message")
	}
	if !containsText(view, "Waiting for peers") {
		t.Error("expected waiting message")
	}
}

func TestPeerList_Render_WithPeers(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	pl.SetPeers([]Peer{
		{ID: "p1", DisplayName: "Alice", DeviceName: "Mac", RTCSupported: true},
		{ID: "p2", DisplayName: "Bob", DeviceName: "PC"},
	})

	view := pl.Render(44)

	if !containsText(view, "Alice") {
		t.Error("expected Alice in view")
	}
	if !containsText(view, "Bob") {
		t.Error("expected Bob in view")
	}
	if !containsText(view, "▸") {
		t.Error("expected selection marker")
	}
	if !containsText(view, "⚡") {
		t.Error("expected RTC indicator for Alice")
	}
	if !containsText(view, "💻") {
		t.Error("expected desktop device icon")
	}
}

func TestPeerList_Render_Selection(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	pl.SetPeers([]Peer{
		{ID: "p1", DisplayName: "Alice", DeviceName: "Mac"},
		{ID: "p2", DisplayName: "Bob", DeviceName: "PC"},
	})

	// First render: Alice selected (▸ icon name)
	view1 := pl.Render(44)
	if !containsText(view1, "▸") || !containsText(view1, "Alice") {
		t.Error("expected Alice to be selected initially")
	}

	// Select Bob
	pl.SelectNext()
	view2 := pl.Render(44)
	if !containsText(view2, "▸") || !containsText(view2, "Bob") {
		t.Error("expected Bob to be selected after SelectNext")
	}
}

func TestPeerList_Render_RoomBadges(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	pl.SetPeers([]Peer{
		{ID: "p1", DisplayName: "Alice", DeviceName: "Mac", RoomType: "secret"},
		{ID: "p2", DisplayName: "Bob", DeviceName: "PC", RoomType: "public"},
		{ID: "p3", DisplayName: "Carol", DeviceName: "Phone", RoomType: "ip"},
	})

	view := pl.Render(60)
	if !containsText(view, "🔒") {
		t.Error("expected lock badge for secret room")
	}
	if !containsText(view, "Secret") {
		t.Error("expected 'Secret' label for secret room")
	}
	if !containsText(view, "🌐") {
		t.Error("expected globe badge for public room")
	}
	if !containsText(view, "Public") {
		t.Error("expected 'Public' label for public room")
	}
	if !containsText(view, "IP") {
		t.Error("expected 'IP' badge for ip room")
	}
}

func TestDetectDeviceType(t *testing.T) {
	tests := []struct {
		name       string
		deviceName string
		expected   deviceType
	}{
		{"iphone", "iPhone", devicePhone},
		{"android", "Android", devicePhone},
		{"android phone", "Android Phone", devicePhone},
		{"mobile", "Mobile Safari", devicePhone},
		{"ipad", "iPad", deviceTablet},
		{"tablet", "Android Tablet", deviceTablet},
		{"mac", "Mac", deviceDesktop},
		{"linux", "Linux", deviceDesktop},
		{"windows", "Windows", deviceDesktop},
		{"pc", "PC", deviceDesktop},
		{"empty", "", deviceDesktop},
		{"case insensitive iphone", "IPHONE", devicePhone},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := detectDeviceType(tt.deviceName)
			if got != tt.expected {
				t.Errorf("detectDeviceType(%q) = %d, want %d", tt.deviceName, got, tt.expected)
			}
		})
	}
}

func TestDeviceIcon(t *testing.T) {
	tests := []struct {
		dt       deviceType
		expected string
	}{
		{deviceDesktop, "💻"},
		{devicePhone, "📱"},
		{deviceTablet, "📱"},
	}
	for _, tt := range tests {
		got := deviceIcon(tt.dt)
		if got != tt.expected {
			t.Errorf("deviceIcon(%d) = %q, want %q", tt.dt, got, tt.expected)
		}
	}
}

func TestPeerList_Render_DeviceIcons(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	pl.SetPeers([]Peer{
		{ID: "p1", DisplayName: "Alice", DeviceName: "Mac"},
		{ID: "p2", DisplayName: "Bob", DeviceName: "iPhone"},
		{ID: "p3", DisplayName: "Carol", DeviceName: "iPad"},
	})

	view := pl.Render(60)
	if !containsText(view, "💻") {
		t.Error("expected desktop icon for Mac")
	}
	if !containsText(view, "📱") {
		t.Error("expected phone icon for iPhone/iPad")
	}
}

func TestPeerList_Render_DeviceNameDimmed(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	pl.SetPeers([]Peer{
		{ID: "p1", DisplayName: "Alice", DeviceName: "Mac"},
	})

	view := pl.Render(44)
	if !containsText(view, "Mac") {
		t.Error("expected device name 'Mac' in view")
	}
}

func TestPeerList_Render_EmptyDisplayName(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	pl.SetPeers([]Peer{
		{ID: "p1", DisplayName: "", DeviceName: "Linux"},
	})

	view := pl.Render(44)
	if !containsText(view, "Unknown") {
		t.Error("expected 'Unknown' for empty display name")
	}
}

func TestPeerList_RoomBadge(t *testing.T) {
	pl := NewPeerList(DefaultTheme())
	tests := []struct {
		roomType string
		contains []string
		empty    bool
	}{
		{"ip", []string{"IP"}, false},
		{"secret", []string{"🔒", "Secret"}, false},
		{"public", []string{"🌐", "Public"}, false},
		{"", nil, true},
		{"unknown", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.roomType, func(t *testing.T) {
			got := pl.roomBadge(tt.roomType)
			if tt.empty && got != "" {
				t.Errorf("expected empty badge for %q, got %q", tt.roomType, got)
			}
			for _, sub := range tt.contains {
				if !strings.Contains(got, sub) {
					t.Errorf("roomBadge(%q) = %q, want it to contain %q", tt.roomType, got, sub)
				}
			}
		})
	}
}

// containsText checks if the string contains the substring, stripping ANSI codes.
func containsText(s, substr string) bool {
	// For simple text matching, just check the raw string since
	// ANSI codes won't appear in the substrings we're checking.
	return contains(s, substr)
}

func contains(s, substr string) bool {
	return len(s) > 0 && len(substr) > 0 && findSubstring(s, substr)
}

func findSubstring(s, substr string) bool {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
