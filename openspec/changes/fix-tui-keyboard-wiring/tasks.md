## 1. Fix quit key

- [ ] 1.1 Change `handleKey` return signature from `*App` to `(*App, tea.Cmd)`
- [ ] 1.2 Return `func() tea.Msg { return tea.Quit() }` when `q` or `ctrl+c` is pressed
- [ ] 1.3 Update `Update` to use the command returned by `handleKey` instead of `nil`
- [ ] 1.4 Update existing `TestApp_HandleKey_Q` test to verify quit behavior

## 2. Delegate keys to sub-widgets

- [ ] 2.1 In `App.Update`, before calling `handleKey`, check if `roomPopover` is visible and delegate key events to it
- [ ] 2.2 In `App.Update`, if in `StatePublicRoom` with a non-nil `publicRoom`, delegate key events to it
- [ ] 2.3 Assign returned sub-widget models back to `a.publicRoom` and `a.roomPopover`
- [ ] 2.4 Ensure `handleKey` handles global keys only when no sub-widget is active

## 3. Wire popover trigger

- [ ] 3.1 Add `j` key case in `handleKey` that calls `showRoomPopover()` when popover is not visible
- [ ] 3.2 Add `esc` case that calls `hideRoomPopover()` when popover is visible (before the existing esc logic)
- [ ] 3.3 Add unit tests for `j` key opening popover and `esc` closing it

## 4. Update existing tests

- [ ] 4.1 Fix `TestApp_HandleKey_Q` — should now test that quit command is returned
- [ ] 4.2 Fix `TestApp_HandleKey_Esc_FromPeerList` — should account for popover close path
- [ ] 4.3 Add tests for key delegation: keys in `StatePublicRoom` route to `publicRoom`
- [ ] 4.4 Add tests for key delegation: keys when popover visible route to `roomPopover`

## 5. Integration tests with teatest v2 (WithInput/WithOutput)

- [ ] 5.1 Create `TestIntegration_Quit` — send `q` keystroke, verify program exits
- [ ] 5.2 Create `TestIntegration_PeerNavigation` — send up/down, verify selection changes, verify rendered output shows correct peer selected
- [ ] 5.3 Create `TestIntegration_DisplayNameEdit` — enter edit mode, type name, confirm, verify name updates
- [ ] 5.4 Create `TestIntegration_PublicRoomCreateFlow` — simulate `SetPublicRoomMode(ModeCreate)`, verify QR and code render, verify CLOSE/LEAVE button rendering
- [ ] 5.5 Create `TestIntegration_PublicRoomJoinFlow` — simulate typing 5-char code, verify JOIN button enables, verify OnJoin callback fires
- [ ] 5.6 Create `TestIntegration_PopoverOpenClose` — press `j`, verify popover renders; press `esc`, verify popover hidden
- [ ] 5.7 Create `TestIntegration_PopoverKeyboardNav` — tab between buttons, enter activates, verify callbacks fire
- [ ] 5.8 Create `TestIntegration_RoomCodeInput` — type characters into input boxes, verify focus advances and JOIN enables
