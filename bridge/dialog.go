package bridge

import (
	"log"

	"github.com/egoist/mygo"
)

// MessageDialog shows a native dialog through MyGo and returns the label of
// the button that was pressed, matching the original Wails binding semantics.
func (a *App) MessageDialog(dialogType, title, message string) (string, error) {
	typ := mygo.MessageInfo
	switch dialogType {
	case "question", "QuestionDialog":
		typ = mygo.MessageQuestion
	case "warning", "WarningDialog":
		typ = mygo.MessageWarning
	case "error", "ErrorDialog":
		typ = mygo.MessageError
	}

	buttons := []string{"确定"}
	if typ == mygo.MessageQuestion {
		buttons = []string{"是", "否"}
	}

	res, err := mygo.Dialog.Message(mygo.MessageOptions{
		Type:          typ,
		Title:         title,
		Message:       message,
		DefaultButton: 0,
		Buttons:       buttons,
	})
	if err != nil {
		log.Println(err)
		return "", err
	}
	if res.Button < 0 || res.Button >= len(buttons) {
		return "", nil
	}
	return buttons[res.Button], nil
}
