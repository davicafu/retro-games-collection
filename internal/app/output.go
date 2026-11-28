package app

import "os"

// syncedOutput is the terminal Bubble Tea draws to. It wraps each write, one
// whole frame, in a synchronized update (DEC mode 2026): a terminal that
// supports it shows the frame at once instead of part new and part old, which
// made moving objects flicker; one that does not ignores the codes. It stays
// an *os.File so Bubble Tea still sees a terminal and follows its size.
type syncedOutput struct{ *os.File }

const (
	beginSync = "\x1b[?2026h"
	endSync   = "\x1b[?2026l"
)

func (o syncedOutput) Write(p []byte) (int, error) {
	buf := make([]byte, 0, len(beginSync)+len(p)+len(endSync))
	buf = append(append(append(buf, beginSync...), p...), endSync...)
	if _, err := o.File.Write(buf); err != nil {
		return 0, err
	}
	return len(p), nil
}
