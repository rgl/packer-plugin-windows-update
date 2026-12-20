package update

import (
	"fmt"
	"io"
	"log"

	"github.com/hashicorp/packer-plugin-sdk/packer"
)

// CapturedUi writes command output to the packer log instead of the ui, and
// keeps it to show on the ui later with Replay.
type CapturedUi struct {
	ui    packer.Ui
	lines []capturedLine
}

type capturedLine struct {
	text    string
	isError bool
}

func NewCapturedUi(ui packer.Ui) *CapturedUi {
	return &CapturedUi{ui: ui}
}

// Replay shows the captured output on the ui.
func (u *CapturedUi) Replay() {
	for _, line := range u.lines {
		if line.isError {
			u.ui.Error(line.text)
		} else {
			u.ui.Say(line.text)
		}
	}
}

func (u *CapturedUi) capture(text string, isError bool) {
	log.Printf("[captured] %s", text)
	u.lines = append(u.lines, capturedLine{text: text, isError: isError})
}

func (u *CapturedUi) Askf(s string, args ...any) (string, error) {
	return u.ui.Askf(s, args...)
}

func (u *CapturedUi) Ask(s string) (string, error) {
	return u.ui.Ask(s)
}

func (u *CapturedUi) Sayf(s string, args ...any) {
	u.capture(fmt.Sprintf(s, args...), false)
}

func (u *CapturedUi) Say(s string) {
	u.capture(s, false)
}

func (u *CapturedUi) Message(s string) {
	u.capture(s, false)
}

func (u *CapturedUi) Errorf(s string, args ...any) {
	u.capture(fmt.Sprintf(s, args...), true)
}

func (u *CapturedUi) Error(s string) {
	u.capture(s, true)
}

func (u *CapturedUi) Machine(t string, args ...string) {
	u.ui.Machine(t, args...)
}

func (u *CapturedUi) TrackProgress(src string, currentSize, totalSize int64, stream io.ReadCloser) (body io.ReadCloser) {
	return u.ui.TrackProgress(src, currentSize, totalSize, stream)
}
