package input

// ChannelInput implements Provider backed by a buffered channel.
// Send is non-blocking — fast key presses are dropped if the channel is full.
type ChannelInput struct {
	ch chan key
}

// key is one key press: the action it stands for, the character it types,
// or both.
type key struct {
	action Action
	r      rune
	tap    *Point
}

// NewChannelInput creates a ChannelInput with the given buffer size.
func NewChannelInput(buffer int) *ChannelInput {
	return &ChannelInput{ch: make(chan key, buffer)}
}

// Send queues an action. Drops if the channel is full (non-blocking).
func (c *ChannelInput) Send(action Action) { c.send(key{action: action}) }

// Type queues a typed character with the action it stands for, if any.
func (c *ChannelInput) Type(r rune) { c.send(key{action: RuneAction(r), r: r}) }

// Tap queues a touch or click on screen cell (x, y).
func (c *ChannelInput) Tap(x, y int) { c.send(key{tap: &Point{X: x, Y: y}}) }

func (c *ChannelInput) send(k key) {
	select {
	case c.ch <- k:
	default:
	}
}

// Poll drains all queued keys into a single FrameInput.
func (c *ChannelInput) Poll() FrameInput {
	var frame FrameInput
	for {
		select {
		case k := <-c.ch:
			if k.action != "" {
				frame.Actions = append(frame.Actions, k.action)
			}
			if k.r != 0 {
				frame.Text = append(frame.Text, k.r)
			}
			if k.tap != nil {
				frame.Taps = append(frame.Taps, *k.tap)
			}
		default:
			return frame
		}
	}
}
