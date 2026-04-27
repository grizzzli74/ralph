package wizard

import (
	"bytes"
	"reflect"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
)

// formKeyMap расширяет привязки поля «текст»: новая строка также по Shift+Enter
// (если терминал отдаёт отдельное событие) и по CSI из Kitty / modifyOtherKeys
// (см. shiftEnterKeyFilter).
func formKeyMap() *huh.KeyMap {
	km := huh.NewDefaultKeyMap()
	km.Text.NewLine = key.NewBinding(
		key.WithKeys("shift+enter", "alt+enter", "ctrl+j"),
		key.WithHelp("Shift+Enter / Alt+Enter / Ctrl+J", "новая строка"),
	)
	return km
}

// shiftEnterKeyFilter превращает неразобранные CSI от Shift+Enter в KeyCtrlJ,
// который в huh совпадает с «новая строка» (как Ctrl+J / LF в терминале).
func shiftEnterKeyFilter(_ tea.Model, msg tea.Msg) tea.Msg {
	b, ok := unknownCSIBytes(msg)
	if !ok || !isShiftEnterCSI(b) {
		return msg
	}
	return tea.KeyMsg{Type: tea.KeyCtrlJ}
}

func unknownCSIBytes(msg tea.Msg) ([]byte, bool) {
	// bubbletea: type unknownCSISequenceMsg []byte (неэкспортированный)
	tn := reflect.TypeOf(msg).String()
	if !strings.HasSuffix(tn, "unknownCSISequenceMsg") {
		return nil, false
	}
	v := reflect.ValueOf(msg)
	if v.Kind() != reflect.Slice || v.Type().Elem().Kind() != reflect.Uint8 {
		return nil, false
	}
	return v.Bytes(), true
}

func isShiftEnterCSI(b []byte) bool {
	switch {
	case bytes.Equal(b, []byte("\x1b[13;2u")):
		return true // Kitty / fixterms: key 13 (Enter), modifier 2 (Shift)
	case bytes.Equal(b, []byte("\x1b[13:2u")):
		return true // альтернативная форма Kitty
	case bytes.Equal(b, []byte("\x1b[27;13;2~")):
		return true // xterm modifyOtherKeys (частый вариант)
	default:
		return false
	}
}
