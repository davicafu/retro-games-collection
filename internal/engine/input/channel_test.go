package input

import "testing"

// ─── ChannelInput ──────────────────────────────────────────────────────────────

func TestChannelInput_SendAndPoll(t *testing.T) {
	ci := NewChannelInput(4)
	ci.Send(ActionUp)
	ci.Send(ActionDown)

	fi := ci.Poll()
	if len(fi.Actions) != 2 {
		t.Fatalf("expected 2 actions, got %d", len(fi.Actions))
	}
	if fi.Actions[0] != ActionUp {
		t.Fatalf("expected first action up, got %q", fi.Actions[0])
	}
	if fi.Actions[1] != ActionDown {
		t.Fatalf("expected second action down, got %q", fi.Actions[1])
	}
}

func TestChannelInput_PollEmpty(t *testing.T) {
	ci := NewChannelInput(4)
	fi := ci.Poll()
	if len(fi.Actions) != 0 {
		t.Fatalf("expected 0 actions from empty channel, got %d", len(fi.Actions))
	}
}

func TestChannelInput_NonBlockingWhenFull(t *testing.T) {
	ci := NewChannelInput(2)
	ci.Send(ActionUp)
	ci.Send(ActionDown)
	// Channel is full now; this send should drop
	ci.Send(ActionLeft)

	fi := ci.Poll()
	if len(fi.Actions) != 2 {
		t.Fatalf("expected 2 actions (drop when full), got %d", len(fi.Actions))
	}
}

func TestChannelInput_DrainsAllOnPoll(t *testing.T) {
	ci := NewChannelInput(4)
	ci.Send(ActionQuit)
	ci.Poll() // drain

	// After drain, channel should be empty
	fi := ci.Poll()
	if len(fi.Actions) != 0 {
		t.Fatalf("expected 0 after drain, got %d", len(fi.Actions))
	}
}
